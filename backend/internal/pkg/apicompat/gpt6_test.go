package apicompat

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGPT63ResponsesConversions(t *testing.T) {
	temperature := 0.7
	for _, model := range []string{"gpt-6.3-astra", "openai/GPT_6.3_ASTRA_2026_12_11"} {
		for _, effort := range []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"} {
			chat, chatErr := ChatCompletionsToResponses(&ChatCompletionsRequest{Model: model, ReasoningEffort: effort, Temperature: &temperature, TopP: &temperature})
			messages, msgErr := AnthropicToResponses(&AnthropicRequest{Model: model, OutputConfig: &AnthropicOutputConfig{Effort: effort}, Temperature: &temperature, TopP: &temperature})
			if effort == "none" || effort == "minimal" {
				require.ErrorContains(t, chatErr, "does not support reasoning effort")
				require.ErrorContains(t, msgErr, "does not support reasoning effort")
				continue
			}
			require.NoError(t, chatErr)
			require.NoError(t, msgErr)
			for _, req := range []*ResponsesRequest{chat, messages} {
				require.Equal(t, effort, req.Reasoning.Effort)
				require.Nil(t, req.Temperature)
				require.Nil(t, req.TopP)
			}
		}
	}
}
