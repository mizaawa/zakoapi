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
			block.Get("type").String() == "image" ||
			nonEmptyJSONString(block.Get("text")) ||
			nonEmptyJSONString(block.Get("thinking")) ||
			nonEmptyJSONString(block.Get("source.data"))
	case kind == "content_block_delta":
		return nonEmptyJSONString(root.Get("delta.text")) ||
			nonEmptyJSONString(root.Get("delta.thinking")) ||
			nonEmptyJSONString(root.Get("delta.partial_json"))
	case strings.HasPrefix(kind, "response."):
		switch kind {
		case "response.output_text.delta", "response.output_audio.delta",
			"response.reasoning_text.delta", "response.reasoning_summary_text.delta",
			"response.function_call_arguments.delta", "response.refusal.delta":
			return nonEmptyJSONString(root.Get("delta"))
		}
		return false
	case kind == "message_start", kind == "message_delta", kind == "message_stop",
		kind == "ping", kind == "error":
		return false
	}

	// Gemini generateContent chunk.
	if parts := root.Get("candidates.0.content.parts"); parts.Exists() {
		for _, part := range parts.Array() {
			if nonEmptyJSONString(part.Get("text")) ||
				nonEmptyJSONString(part.Get("functionCall.name")) ||
				nonEmptyJSONString(part.Get("inlineData.data")) ||
				nonEmptyJSONString(part.Get("executableCode.code")) ||
				nonEmptyJSONString(part.Get("codeExecutionResult.outcome")) {
				return true
			}
		}
		return false
	}

	// OpenAI chat-completions chunk, including OpenAI-compatible resellers.
	delta := root.Get("choices.0.delta")
	if delta.Exists() {
		return nonEmptyJSONString(delta.Get("content")) ||
			nonEmptyJSONString(delta.Get("reasoning_content")) ||
			nonEmptyJSONString(delta.Get("reasoning")) ||
			nonEmptyJSONString(delta.Get("tool_calls.0.function.arguments")) ||
			nonEmptyJSONString(delta.Get("tool_calls.0.function.name"))
	}
	return false
}

// nonEmptyJSONString reports whether a field is a non-empty JSON string. gjson's
// String() on arrays and objects returns their raw JSON, which would otherwise
// make an empty content array look like model output.
func nonEmptyJSONString(value gjson.Result) bool {
	return value.Type == gjson.String && value.String() != ""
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
			block.Type == "image" ||
			block.Text != "" ||
			block.Thinking != "" ||
			block.Source != nil
	case "content_block_delta":
		delta := event.Delta
		if delta == nil {
			return false
		}
		return delta.Text != "" || delta.Thinking != "" || delta.PartialJSON != ""
	}
	return false
}
