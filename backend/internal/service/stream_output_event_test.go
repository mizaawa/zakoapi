package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
)

func TestStreamPayloadCarriesModelOutput(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		want    bool
	}{
		// Anthropic Messages SSE.
		{"anthropic message_start", `{"type":"message_start","message":{"usage":{"input_tokens":10}}}`, false},
		{"anthropic message_delta usage only", `{"type":"message_delta","usage":{"output_tokens":5}}`, false},
		{"anthropic message_stop", `{"type":"message_stop"}`, false},
		{"anthropic ping", `{"type":"ping"}`, false},
		{"anthropic empty text block", `{"type":"content_block_start","content_block":{"type":"text","text":""}}`, false},
		{"anthropic tool_use block", `{"type":"content_block_start","content_block":{"type":"tool_use","name":"search"}}`, true},
		{"anthropic image block", `{"type":"content_block_start","content_block":{"type":"image","source":{"type":"base64","data":"iVBORw0KGgo="}}}`, true},
		{"anthropic text delta", `{"type":"content_block_delta","delta":{"type":"text_delta","text":"hi"}}`, true},
		{"anthropic thinking delta", `{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"hmm"}}`, true},
		{"anthropic partial json", `{"type":"content_block_delta","delta":{"type":"input_json_delta","partial_json":"{\"a\""}}`, true},
		{"anthropic signature only", `{"type":"content_block_delta","delta":{"type":"signature_delta","signature":"sig"}}`, false},

		// OpenAI Responses SSE.
		{"responses created", `{"type":"response.created","response":{"id":"resp_1"}}`, false},
		{"responses completed", `{"type":"response.completed","response":{"usage":{"output_tokens":5}}}`, false},
		{"responses text delta", `{"type":"response.output_text.delta","delta":"hi"}`, true},
		{"responses empty text delta", `{"type":"response.output_text.delta","delta":""}`, false},
		{"responses reasoning delta", `{"type":"response.reasoning_summary_text.delta","delta":"think"}`, true},
		{"responses function args delta", `{"type":"response.function_call_arguments.delta","delta":"{\"q\":"}`, true},
		{"responses non-string delta", `{"type":"response.output_text.delta","delta":{}}`, false},

		// Gemini generateContent chunks.
		{"gemini text part", `{"candidates":[{"content":{"parts":[{"text":"hi"}]}}]}`, true},
		{"gemini function call", `{"candidates":[{"content":{"parts":[{"functionCall":{"name":"run"}}]}}]}`, true},
		{"gemini inline image", `{"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"image/png","data":"iVBORw0KGgo="}}]}}]}`, true},
		{"gemini executable code", `{"candidates":[{"content":{"parts":[{"executableCode":{"code":"print(1)"}}]}}]}`, true},
		{"gemini code result", `{"candidates":[{"content":{"parts":[{"codeExecutionResult":{"outcome":"OUTCOME_OK"}}]}}]}`, true},
		{"gemini usage only", `{"usageMetadata":{"promptTokenCount":3,"candidatesTokenCount":2}}`, false},
		{"gemini empty candidates", `{"candidates":[{"content":{"parts":[]}}]}`, false},
		{"gemini no content", `{"candidates":[{"finishReason":"STOP"}]}`, false},

		// OpenAI chat-completions chunks.
		{"chat content delta", `{"choices":[{"delta":{"content":"hi"}}]}`, true},
		{"chat role only", `{"choices":[{"delta":{"role":"assistant"}}]}`, false},
		{"chat reasoning delta", `{"choices":[{"delta":{"reasoning_content":"think"}}]}`, true},
		{"chat tool args delta", `{"choices":[{"delta":{"tool_calls":[{"function":{"name":"run","arguments":"{}"}}]}}]}`, true},
		{"chat finish only", `{"choices":[{"delta":{},"finish_reason":"stop"}]}`, false},
		{"chat non-string content", `{"choices":[{"delta":{"content":[]}}]}`, false},
		{"chat non-string reasoning", `{"choices":[{"delta":{"reasoning_content":{}}}]}`, false},

		// Unknown "type" values still fall through to the payload shapes.
		{"chat chunk with unknown type", `{"type":"chunk","choices":[{"delta":{"content":"hi"}}]}`, true},

		{"done", `[DONE]`, false},
		{"empty", ``, false},
		{"invalid json", `not json`, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, streamPayloadCarriesModelOutput([]byte(tc.payload)))
		})
	}
}

func TestSSEBlockCarriesModelOutput(t *testing.T) {
	require.True(t, sseBlockCarriesModelOutput([]byte("event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"hi\"}}\n\n")))
	require.True(t, sseBlockCarriesModelOutput([]byte("data:{\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n")))
	require.False(t, sseBlockCarriesModelOutput([]byte("event: message_start\ndata: {\"type\":\"message_start\"}\n\n")))
	require.False(t, sseBlockCarriesModelOutput([]byte("event: ping\n")))
	require.False(t, sseBlockCarriesModelOutput(nil))
}

func TestAnthropicStreamEventCarriesOutput(t *testing.T) {
	require.True(t, anthropicStreamEventCarriesOutput(&apicompat.AnthropicStreamEvent{
		Type:  "content_block_delta",
		Delta: &apicompat.AnthropicDelta{Type: "text_delta", Text: "hi"},
	}))
	require.True(t, anthropicStreamEventCarriesOutput(&apicompat.AnthropicStreamEvent{
		Type:  "content_block_delta",
		Delta: &apicompat.AnthropicDelta{Type: "input_json_delta", PartialJSON: "{"},
	}))
	require.True(t, anthropicStreamEventCarriesOutput(&apicompat.AnthropicStreamEvent{
		Type:         "content_block_start",
		ContentBlock: &apicompat.AnthropicContentBlock{Type: "tool_use"},
	}))
	require.False(t, anthropicStreamEventCarriesOutput(&apicompat.AnthropicStreamEvent{
		Type:  "message_start",
		Usage: &apicompat.AnthropicUsage{InputTokens: 1},
	}))
	require.False(t, anthropicStreamEventCarriesOutput(&apicompat.AnthropicStreamEvent{
		Type:  "content_block_delta",
		Delta: &apicompat.AnthropicDelta{Type: "signature_delta", Signature: "sig"},
	}))
	require.False(t, anthropicStreamEventCarriesOutput(nil))
}
