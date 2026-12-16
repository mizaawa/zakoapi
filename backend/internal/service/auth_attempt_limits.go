package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	errAuthAttemptLimit     = infraerrors.TooManyRequests("AUTH_ATTEMPT_LIMIT", "Too many attempts, please try again later")
	errAuthLimitUnavailable = infraerrors.ServiceUnavailable("AUTH_LIMIT_UNAVAILABLE", "Authentication temporarily unavailable")
)

type authAttemptLimitsKey struct{}

type authAttemptLimits struct {
	source string
	allow  func(context.Context, string, int, time.Duration) (bool, error)
}

// WithPublicAuthLimits attaches a trusted network identity to the entire public
// auth group, including callbacks. Charge at credential verification and actual
// signup, not at OAuth redirects, so returning users do not consume signup quota.
func WithPublicAuthLimits(ctx context.Context, clientIP string, allow func(context.Context, string, int, time.Duration) (bool, error)) context.Context {
	source := "unknown"
	if addr, err := netip.ParseAddr(clientIP); err == nil {
		addr = addr.Unmap()
		source = addr.String()
		if addr.Is6() {
			source = netip.PrefixFrom(addr, 64).Masked().String()
		}
	}
	return context.WithValue(ctx, authAttemptLimitsKey{}, authAttemptLimits{source: source, allow: allow})
}

func (l authAttemptLimits) check(ctx context.Context, bucket, value string, limit int, window time.Duration) error {
	if l.allow == nil {
		return errAuthLimitUnavailable
	}
	// Keep raw account identifiers and addresses out of cache keys and diagnostics.
	digest := sha256.Sum256([]byte(value))
	ok, err := l.allow(ctx, "auth:"+bucket+":"+hex.EncodeToString(digest[:]), limit, window)
	if err != nil {
		return errAuthLimitUnavailable
	}
	if !ok {
		return errAuthAttemptLimit
	}
	return nil
}

func checkPasswordAttempt(ctx context.Context, email string) error {
	limits, public := ctx.Value(authAttemptLimitsKey{}).(authAttemptLimits)
	if !public {
		return nil
	}
	if err := limits.check(ctx, "password-network", limits.source, 60, 15*time.Minute); err != nil {
		return err
	}
	return limits.check(ctx, "password-account", strings.ToLower(strings.TrimSpace(email)), 10, 2*time.Minute)
}

func checkSignupAttempt(ctx context.Context) error {
	limits, public := ctx.Value(authAttemptLimitsKey{}).(authAttemptLimits)
	if !public {
		return nil
	}
	return limits.check(ctx, "signup-network", limits.source, 10, time.Hour)
}
