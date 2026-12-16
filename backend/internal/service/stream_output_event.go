package service

import (
	"bytes"
	"strings"

	"github.com/tidwall/gjson"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
)

// The usage log stores first_token_ms as the moment the first *output token*
// reached the gateway. Per-request output speed after the first token divides
// the tokens emitted afterwards by the time left in the request, so latching
// on the first SSE frame (normally message_start / response.created metadata,
// a heartbeat, or a role-only chunk) would systematically understate it.
//
// streamPayloadCarriesModelOutput is the shared gate for that timestamp: it
// reports whether one upstream event payload carries generated output — text,
// reasoning, tool-call arguments or a tool-use block — rather than stream
// metadata. It understands the Anthropic Messages SSE, OpenAI Responses SSE,
// Gemini generateContent and OpenAI chat-completions chunk shapes, which cover
// every upstream protocol the gateway forwards.
func streamPayloadCarriesModelOutput(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("[DONE]")) || !gjson.ValidBytes(trimmed) {
		return false
	}
	root := gjson.ParseBytes(trimmed)

	kind := root.Get("type").String()
	switch {
	case kind == "content_block_start":
		block := root.Get("content_block")
		return block.Get("type").String() == "tool_use" ||
			block.Get("type").String() == "server_tool_use" ||
			block.Get("text").String() != "" ||
			block.Get("thinking").String() != ""
	case kind == "content_block_delta":
		return root.Get("delta.text").String() != "" ||
			root.Get("delta.thinking").String() != "" ||
			root.Get("delta.partial_json").String() != ""
	case strings.HasPrefix(kind, "response."):
		switch kind {
		case "response.output_text.delta", "response.output_audio.delta",
			"response.reasoning_text.delta", "response.reasoning_summary_text.delta",
			"response.function_call_arguments.delta", "response.refusal.delta":
			return root.Get("delta").String() != ""
		}
		return false
	case kind == "message_start", kind == "message_delta", kind == "message_stop",
		kind == "ping", kind == "error":
		return false
	}

	// Gemini generateContent chunk.
	if parts := root.Get("candidates.0.content.parts"); parts.Exists() {
		for _, part := range parts.Array() {
			if part.Get("text").String() != "" || part.Get("functionCall.name").String() != "" {
				return true
			}
		}
		return false
	}

	// OpenAI chat-completions chunk, including OpenAI-compatible resellers.
	delta := root.Get("choices.0.delta")
	if delta.Exists() {
		return delta.Get("content").String() != "" ||
			delta.Get("reasoning_content").String() != "" ||
			delta.Get("reasoning").String() != "" ||
			delta.Get("tool_calls.0.function.arguments").String() != "" ||
			delta.Get("tool_calls.0.function.name").String() != ""
	}
	return false
}

// sseBlockCarriesModelOutput reports whether a raw SSE block (one or more
// "data:" lines) carries generated output.
func sseBlockCarriesModelOutput(block []byte) bool {
	for _, line := range bytes.Split(block, []byte("\n")) {
		trimmed := bytes.TrimSpace(line)
		if !bytes.HasPrefix(trimmed, []byte("data:")) {
			continue
		}
		if streamPayloadCarriesModelOutput(bytes.TrimSpace(bytes.TrimPrefix(trimmed, []byte("data:")))) {
			return true
		}
	}
	return false
}

// anthropicStreamEventCarriesOutput is the parsed-event equivalent of
// streamPayloadCarriesModelOutput for Anthropic Messages events.
func anthropicStreamEventCarriesOutput(event *apicompat.AnthropicStreamEvent) bool {
	if event == nil {
		return false
	}
	switch event.Type {
	case "content_block_start":
		block := event.ContentBlock
		if block == nil {
			return false
		}
		return block.Type == "tool_use" ||
			block.Type == "server_tool_use" ||
			block.Text != "" ||
			block.Thinking != ""
	case "content_block_delta":
		delta := event.Delta
		if delta == nil {
			return false
		}
		return delta.Text != "" || delta.Thinking != "" || delta.PartialJSON != ""
	}
	return false
}
