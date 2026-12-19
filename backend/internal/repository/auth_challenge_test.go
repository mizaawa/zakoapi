package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestAuthChallengesSingleUseAndAttemptBudget(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	ctx := context.Background()
	cache := NewEmailCache(client)
	svc := service.NewEmailService(nil, cache)
	const email = "user@example.test"
	now := time.Now().UTC()
	challenge := &service.VerificationCodeData{Code: "018625", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	parallel := func(call func() error) int {
		results := make(chan error, 12)
		for range 12 {
			go func() { results <- call() }()
		}
		successes := 0
		for range 12 {
			if <-results == nil {
				successes++
			}
		}
		return successes
	}
	require.NoError(t, cache.SetVerificationCode(ctx, email, challenge, time.Minute))
	server.FastForward(10 * time.Second)
	require.Zero(t, parallel(func() error { return svc.VerifyCode(ctx, email, "wrong") }))
	current, err := cache.GetVerificationCode(ctx, email)
	require.NoError(t, err)
	require.Equal(t, 5, current.Attempts)
	require.LessOrEqual(t, server.TTL(verifyCodeKey(email)), 50*time.Second)
	require.ErrorIs(t, svc.VerifyCode(ctx, email, challenge.Code), service.ErrVerifyCodeMaxAttempts)
	require.NoError(t, cache.SetVerificationCode(ctx, email, challenge, time.Minute))
	require.Equal(t, 1, parallel(func() error { return svc.VerifyCode(ctx, email, challenge.Code) }))
	ok, err := cache.CommitVerificationAttempt(ctx, email, false, *challenge, false)
	require.NoError(t, err)
	require.False(t, ok)
	require.False(t, server.Exists(verifyCodeKey(email)))
	const token = "reset-test-token"
	sum := sha256.Sum256([]byte(token))
	reset := &service.PasswordResetTokenData{Digest: hex.EncodeToString(sum[:]), CreatedAt: now}
	require.NoError(t, cache.SetPasswordResetToken(ctx, email, reset, time.Minute))
	require.ErrorIs(t, svc.ConsumePasswordResetToken(ctx, email, "wrong"), service.ErrInvalidResetToken)
	require.Equal(t, 1, parallel(func() error { return svc.ConsumePasswordResetToken(ctx, email, token) }))
	replacement := &service.PasswordResetTokenData{Token: "pre-upgrade", CreatedAt: now}
	require.NoError(t, cache.SetPasswordResetToken(ctx, email, replacement, time.Minute))
	ok, err = cache.ConsumeResetChallenge(ctx, email, *reset)
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, svc.ConsumePasswordResetToken(ctx, email, "pre-upgrade"))
	totp := NewTotpCache(client)
	require.NoError(t, totp.SetLoginSession(ctx, "test-ticket", &service.TotpLoginSession{UserID: 3}, time.Minute))
	require.NotContains(t, server.Keys(), totpLoginKeyPrefix+"test-ticket")
	require.Equal(t, 1, parallel(func() error { return totp.DeleteLoginSession(ctx, "test-ticket") }))
}
