package dto

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyFromService_MapsLastUsedAt(t *testing.T) {
	lastUsed := time.Now().UTC().Truncate(time.Second)
	lastUsedIP := "203.0.113.10"
	src := &service.APIKey{
		ID:                 1,
		UserID:             2,
		Key:                "sk-map-last-used",
		Name:               "Mapper",
		Status:             service.StatusActive,
		LastUsedAt:         &lastUsed,
		LastUsedIP:         &lastUsedIP,
		CurrentConcurrency: 3,
	}

	out := OwnedAPIKeyFromService(src, 2)
	require.NotNil(t, out)
	require.NotNil(t, out.LastUsedAt)
	require.WithinDuration(t, lastUsed, *out.LastUsedAt, time.Second)
	require.NotNil(t, out.LastUsedIP)
	require.Equal(t, lastUsedIP, *out.LastUsedIP)
	require.Equal(t, 3, out.CurrentConcurrency)
	require.Equal(t, src.Key, out.Key, "the keys page copies the full key from list responses")
}

func TestAPIKeyFromService_MapsNilLastUsedAt(t *testing.T) {
	src := &service.APIKey{
		ID:     1,
		UserID: 2,
		Key:    "sk-map-last-used-nil",
		Name:   "MapperNil",
		Status: service.StatusActive,
	}

	out := APIKeyFromService(src)
	require.NotNil(t, out)
	require.Nil(t, out.LastUsedAt)
	require.Nil(t, out.LastUsedIP)
}

func TestKeyCredentialsRequireAuthenticatedOwner(t *testing.T) {
	key := service.APIKey{ID: 42, UserID: 9, Key: "test-value-1234"}
	require.Equal(t, "****1234", APIKeyFromService(&key).Key)
	require.Nil(t, OwnedAPIKeyFromService(&key, 8))
	require.Nil(t, OwnedAPIKeyFromService(&key, 0))
	require.Equal(t, key.Key, OwnedAPIKeyFromService(&key, 9).Key)
	internal := key
	internal.Purpose = service.APIKeyPurposeChannelMonitor
	require.Nil(t, OwnedAPIKeyFromService(&internal, 9))
	require.Empty(t, APIKeyFromService(&internal).Key)
	other := key
	other.UserID = 10
	out := UserFromService(&service.User{ID: 9, APIKeys: []service.APIKey{key, internal, other}})
	require.Len(t, out.APIKeys, 1)
	require.Equal(t, "****1234", out.APIKeys[0].Key)
}
