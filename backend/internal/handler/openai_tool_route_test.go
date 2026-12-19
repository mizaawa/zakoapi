package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestChatOnlyToolRouteMixedPool(t *testing.T) {
	for _, body := range []string{`{"tools":[{"type":"function","name":"lookup"}]}`, `{"functions":[{"name":"lookup"}]}`, `{"input":[{"type":"additional_tools","tools":[{"type":"function","name":"lookup"}]}]}`} {
		route := service.NewToolRoute([]byte(body), "public", service.ChannelMappingResult{Mapped: true, MappedModel: "alias"}, "", false)
		chat := &service.Account{ID: 1, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"alias": "gpt-6.3-astra"}}, Extra: map[string]any{"openai_responses_mode": "force_chat_completions"}}
		released := 0
		excluded := map[int64]struct{}{}
		selection := &service.AccountSelectionResult{Account: chat, Acquired: true, ReleaseFunc: func() { released++ }}
		require.True(t, skipChatOnlyToolAccount(route, selection, excluded))
		require.Equal(t, 1, released)
		require.Nil(t, selection.ReleaseFunc)
		require.Contains(t, excluded, int64(1))
		compatible := *chat
		compatible.ID = 2
		compatible.Extra = map[string]any{"openai_responses_mode": "force_responses"}
		require.False(t, skipChatOnlyToolAccount(route, &service.AccountSelectionResult{Account: &compatible}, excluded))
		require.Len(t, excluded, 1)
		require.False(t, service.NewToolRoute([]byte(`{"input":"plain text"}`), "gpt-6.3-astra", service.ChannelMappingResult{}, "", false).NeedsDifferentAccount(chat))
		require.True(t, service.NewToolRoute([]byte(body), "public", service.ChannelMappingResult{}, "gpt-6.3-astra", true).NeedsDifferentAccount(chat))
		for _, platform := range []string{service.PlatformCustom, service.PlatformGrok, service.PlatformGemini, service.PlatformAnthropic} {
			other := *chat
			other.Platform = platform
			require.False(t, route.NeedsDifferentAccount(&other))
		}
	}
}
