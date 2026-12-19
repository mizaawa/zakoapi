package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPublicAuthLimitsShareAccountAndIPv6Network(t *testing.T) {
	counts := make(map[string]int)
	allow := func(_ context.Context, key string, limit int, _ time.Duration) (bool, error) {
		require.NotContains(t, key, "example.test")
		require.NotContains(t, key, "2001:db8")
		counts[key]++
		return counts[key] <= limit, nil
	}
	source := func(ip string) context.Context { return WithPublicAuthLimits(context.Background(), ip, allow) }
	first := source("2001:db8:1::1")
	for range 10 {
		require.NoError(t, checkPasswordAttempt(first, " Alice@Example.Test "))
		require.NoError(t, checkSignupAttempt(first))
	}
	other := source("2001:db8:2::1")
	require.ErrorIs(t, checkPasswordAttempt(other, "alice@example.test"), errAuthAttemptLimit)
	require.NoError(t, checkPasswordAttempt(other, "bob@example.test"))
	require.ErrorIs(t, checkSignupAttempt(source("2001:db8:1::2")), errAuthAttemptLimit)
	require.NoError(t, checkSignupAttempt(other))
}

func TestPublicAuthLimitsFailClosed(t *testing.T) {
	for _, fail := range []string{"password-account", "password-network", "signup-network"} {
		ctx := WithPublicAuthLimits(context.Background(), "192.0.2.1", func(_ context.Context, key string, _ int, _ time.Duration) (bool, error) {
			if strings.Contains(key, fail) {
				return true, errors.New("store unavailable")
			}
			return true, nil
		})
		if fail == "signup-network" {
			require.ErrorIs(t, checkSignupAttempt(ctx), errAuthLimitUnavailable)
			continue
		}
		require.ErrorIs(t, checkPasswordAttempt(ctx, "alice@example.test"), errAuthLimitUnavailable)
	}
}

func TestPasswordResetChallengeIsNotBearerData(t *testing.T) {
	challenge := newResetChallenge("reset-token")
	require.Empty(t, challenge.Token)
	require.True(t, challenge.matches("reset-token"))
	require.False(t, challenge.matches(challenge.Digest))
	require.False(t, challenge.matches(""))
}

func TestPendingLoginRejectsChangedCredentials(t *testing.T) {
	user := &User{ID: 3, PasswordHash: "before", Status: StatusActive, TotpEnabled: true}
	session := &TotpLoginSession{UserID: 3, TokenVersion: resolvedTokenVersion(user), TokenExpiry: time.Now().Add(time.Minute)}
	user.PasswordHash = "after"
	require.ErrorIs(t, (&TotpService{}).ConsumeLoginSession(context.Background(), "test", session, user), ErrTotpInvalidCode)
}
