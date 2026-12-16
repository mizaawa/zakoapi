package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	ChannelMonitorTimestampHeader = "X-Sub2API-Monitor-Timestamp"
	ChannelMonitorSignatureHeader = "X-Sub2API-Monitor-Signature"

	channelMonitorAttestationLabel = "sub2api/channel-monitor-attestation/v2"
	channelMonitorAttestationSkew  = 90 * time.Second
	maxMonitorProofBodyBytes       = 2 << 20
)

var ErrChannelMonitorAttestationUnavailable = errors.New("channel monitor attestation is unavailable")

// ChannelMonitorAttestor proves that a request using a managed monitor key was
// created by this deployment's monitor runner. The raw API key alone is not
// sufficient to use a managed credential.
type ChannelMonitorAttestor struct {
	key []byte
}

// NewChannelMonitorAttestor derives a domain-separated HMAC key from the
// deployment encryption key. The configured value is expected to be the same
// 32-byte hex key used by SecretEncryptor.
func NewChannelMonitorAttestor(encryptionKeyHex string) (*ChannelMonitorAttestor, error) {
	master, err := hex.DecodeString(strings.TrimSpace(encryptionKeyHex))
	if err != nil || len(master) != 32 {
		return nil, ErrChannelMonitorAttestationUnavailable
	}
	mac := hmac.New(sha256.New, master)
	_, _ = mac.Write([]byte(channelMonitorAttestationLabel))
	return &ChannelMonitorAttestor{key: mac.Sum(nil)}, nil
}

// SignRequest adds a short-lived request signature. body must be the exact
// bytes that will be sent by req.
func (a *ChannelMonitorAttestor) SignRequest(req *http.Request, apiKey string, body []byte) error {
	return a.signRequestAt(req, apiKey, body, time.Now())
}

func (a *ChannelMonitorAttestor) signRequestAt(req *http.Request, apiKey string, body []byte, now time.Time) error {
	if a == nil || len(a.key) == 0 || req == nil || req.URL == nil || strings.TrimSpace(apiKey) == "" {
		return ErrChannelMonitorAttestationUnavailable
	}
	timestamp := strconv.FormatInt(now.Unix(), 10)
	// Two identical probes in the same second must still have distinct proofs.
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return fmt.Errorf("generate monitor nonce: %w", err)
	}
	nonce := hex.EncodeToString(random[:])
	signature := nonce + "." + a.signature(timestamp, nonce, req.Method, requestAttestationPath(req), body, apiKey)
	req.Header.Set(ChannelMonitorTimestampHeader, timestamp)
	req.Header.Set(ChannelMonitorSignatureHeader, signature)
	return nil
}

// ValidateRequest checks the proof only. Gateway authentication must also
// consume it with AcceptRequest to prevent replay across replicas.
func (a *ChannelMonitorAttestor) ValidateRequest(req *http.Request, apiKey string) bool {
	if a == nil || len(a.key) == 0 || req == nil || req.URL == nil || strings.TrimSpace(apiKey) == "" {
		return false
	}
	if req.Method != http.MethodPost || req.ContentLength > maxMonitorProofBodyBytes ||
		len(req.Header.Values(ChannelMonitorTimestampHeader)) != 1 ||
		len(req.Header.Values(ChannelMonitorSignatureHeader)) != 1 {
		return false
	}
	timestamp := strings.TrimSpace(req.Header.Get(ChannelMonitorTimestampHeader))
	provided := strings.TrimSpace(req.Header.Get(ChannelMonitorSignatureHeader))
	unixSeconds, err := strconv.ParseInt(timestamp, 10, 64)
	nonce, signature, ok := strings.Cut(provided, ".")
	if err != nil || !ok || len(nonce) != 32 || len(signature) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return false
	}
	if _, err := hex.DecodeString(nonce); err != nil {
		return false
	}
	delta := time.Since(time.Unix(unixSeconds, 0))
	if delta < -channelMonitorAttestationSkew || delta > channelMonitorAttestationSkew {
		return false
	}

	body, err := readAndRestoreRequestBody(req)
	if err != nil {
		return false
	}
	expected := a.signature(timestamp, nonce, req.Method, requestAttestationPath(req), body, apiKey)
	return hmac.Equal([]byte(signature), []byte(expected))
}

// MonitorNonceStore must atomically reject a second use until the proof expires.
type MonitorNonceStore interface {
	ConsumeMonitorNonce(ctx context.Context, nonce string, ttl time.Duration) (bool, error)
}

// AcceptRequest validates a proof and atomically consumes it across gateway replicas.
func (a *ChannelMonitorAttestor) AcceptRequest(req *http.Request, apiKey string, store MonitorNonceStore) bool {
	if store == nil || !a.ValidateRequest(req, apiKey) {
		return false
	}
	// Claim only authenticated nonces. Cover both ends of the accepted clock skew.
	nonce, _, _ := strings.Cut(strings.TrimSpace(req.Header.Get(ChannelMonitorSignatureHeader)), ".")
	accepted, err := store.ConsumeMonitorNonce(req.Context(), nonce, 2*channelMonitorAttestationSkew+time.Second)
	return err == nil && accepted
}

func (a *ChannelMonitorAttestor) signature(timestamp, nonce, method, path string, body []byte, apiKey string) string {
	bodyHash := sha256.Sum256(body)
	keyHash := sha256.Sum256([]byte(apiKey))
	canonical := strings.Join([]string{
		timestamp,
		nonce,
		strings.ToUpper(strings.TrimSpace(method)),
		path,
		hex.EncodeToString(bodyHash[:]),
		hex.EncodeToString(keyHash[:]),
	}, "\n")
	mac := hmac.New(sha256.New, a.key)
	_, _ = mac.Write([]byte(canonical))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func requestAttestationPath(req *http.Request) string {
	path := req.URL.EscapedPath()
	if path == "" {
		path = "/"
	}
	if req.URL.RawQuery != "" {
		path += "?" + req.URL.RawQuery
	}
	return path
}

func readAndRestoreRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil {
		return nil, nil
	}
	body, err := io.ReadAll(io.LimitReader(req.Body, maxMonitorProofBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read attested request body: %w", err)
	}
	if len(body) > maxMonitorProofBodyBytes {
		return nil, errors.New("monitor request exceeds body limit")
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}
