package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChannelMonitorAttestationRoundTripRestoresBody(t *testing.T) {
	attestor, err := NewChannelMonitorAttestor(strings.Repeat("42", 32))
	require.NoError(t, err)
	body := []byte(`{"model":"gpt-test","messages":[]}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions?probe=1", strings.NewReader(string(body)))

	require.NoError(t, attestor.SignRequest(req, "sk-managed", body))
	require.True(t, attestor.ValidateRequest(req, "sk-managed"))
	restored, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	require.Equal(t, body, restored)
}

func TestChannelMonitorAttestationRejectsTamperingAndExpiry(t *testing.T) {
	attestor, err := NewChannelMonitorAttestor(strings.Repeat("42", 32))
	require.NoError(t, err)
	body := []byte(`{"model":"gpt-test"}`)

	tests := []struct {
		name   string
		mutate func(*http.Request)
		key    string
		at     time.Time
	}{
		{name: "body", mutate: func(req *http.Request) { req.Body = io.NopCloser(strings.NewReader(`{"model":"other"}`)) }, key: "sk-managed"},
		{name: "method", mutate: func(req *http.Request) { req.Method = http.MethodPut }, key: "sk-managed"},
		{name: "path", mutate: func(req *http.Request) { req.URL.Path = "/v1/responses" }, key: "sk-managed"},
		{name: "query", mutate: func(req *http.Request) { req.URL.RawQuery = "alt=sse" }, key: "sk-managed"},
		{name: "forged signature", mutate: func(req *http.Request) { req.Header.Set(ChannelMonitorSignatureHeader, strings.Repeat("a", 43)) }, key: "sk-managed"},
		{name: "key", key: "sk-leaked-copy"},
		{name: "expired", key: "sk-managed", at: time.Now().Add(-2 * channelMonitorAttestationSkew)},
		{name: "future", key: "sk-managed", at: time.Now().Add(2 * channelMonitorAttestationSkew)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			at := tt.at
			if at.IsZero() {
				at = time.Now()
			}
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(string(body)))
			require.NoError(t, attestor.signRequestAt(req, "sk-managed", body, at))
			if tt.mutate != nil {
				tt.mutate(req)
			}
			require.False(t, attestor.ValidateRequest(req, tt.key))
		})
	}
}

func TestChannelMonitorAttestorRejectsInvalidSecret(t *testing.T) {
	_, err := NewChannelMonitorAttestor("not-a-32-byte-hex-key")
	require.ErrorIs(t, err, ErrChannelMonitorAttestationUnavailable)
}

func TestMonitorNonceBoundToProofAndRequiresSharedStore(t *testing.T) {
	a, err := NewChannelMonitorAttestor(strings.Repeat("42", 32))
	require.NoError(t, err)
	at := time.Now()
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	require.NoError(t, a.signRequestAt(req, "test", nil, at))
	first := req.Header.Get(ChannelMonitorSignatureHeader)
	require.NoError(t, a.signRequestAt(req, "test", nil, at))
	second := req.Header.Get(ChannelMonitorSignatureHeader)
	require.NotEqual(t, first, second)
	require.True(t, a.ValidateRequest(req, "test"))
	require.False(t, a.AcceptRequest(req, "test", nil))
	req.Header.Set(ChannelMonitorSignatureHeader, first[:32]+second[32:])
	require.False(t, a.ValidateRequest(req, "test"))
	req.Header.Add(ChannelMonitorSignatureHeader, first)
	require.False(t, a.ValidateRequest(req, "test"))
}

type testMonitorNonceStore struct {
	nonce string
	ttl   time.Duration
	err   error
}

func (s *testMonitorNonceStore) ConsumeMonitorNonce(_ context.Context, nonce string, ttl time.Duration) (bool, error) {
	if s.nonce == nonce {
		return false, nil
	}
	s.nonce, s.ttl = nonce, ttl
	return true, s.err
}

func TestMonitorProofConsumption(t *testing.T) {
	a, err := NewChannelMonitorAttestor(strings.Repeat("42", 32))
	require.NoError(t, err)
	store := &testMonitorNonceStore{}
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader("{}"))
	require.NoError(t, a.SignRequest(req, "test", []byte("{}")))
	require.False(t, a.AcceptRequest(req, "wrong", store))
	require.Empty(t, store.nonce)
	require.True(t, a.AcceptRequest(req, "test", store))
	require.Greater(t, store.ttl, 2*channelMonitorAttestationSkew)
	require.False(t, a.AcceptRequest(req, "test", store))
	require.NoError(t, a.SignRequest(req, "test", []byte("{}")))
	store.err = errors.New("store unavailable")
	require.False(t, a.AcceptRequest(req, "test", store))
}

func TestMonitorBodyBoundForUnknownContentLength(t *testing.T) {
	a, err := NewChannelMonitorAttestor(strings.Repeat("42", 32))
	require.NoError(t, err)
	body := strings.Repeat("a", maxMonitorProofBodyBytes+1)
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(body))
	req.ContentLength = -1
	require.NoError(t, a.SignRequest(req, "test", []byte(body)))
	require.False(t, a.ValidateRequest(req, "test"))
}
