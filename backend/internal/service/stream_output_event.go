package service

import (
	"bytes"
	"strings"

	"github.com/tidwall/gjson"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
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
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("[DONE]")) {
		return false
	}
	kind := strings.TrimSpace(gjson.GetBytes(trimmed, "type").String())
	if strings.HasPrefix(kind, "response.") {
		return openai_compat.ResponsesEventCarriesOutput(kind, trimmed)
	}
	if !gjson.ValidBytes(trimmed) {
		return false
	}
	root := gjson.ParseBytes(trimmed)

	switch kind {
	case "content_block_start":
		block := root.Get("content_block")
		return block.Get("type").String() == "tool_use" ||
			block.Get("type").String() == "server_tool_use" ||
			block.Get("type").String() == "image" ||
			nonEmptyJSONString(block.Get("text")) ||
			nonEmptyJSONString(block.Get("thinking")) ||
			nonEmptyJSONString(block.Get("source.data"))
	case "content_block_delta":
		return nonEmptyJSONString(root.Get("delta.text")) ||
			nonEmptyJSONString(root.Get("delta.thinking")) ||
			nonEmptyJSONString(root.Get("delta.partial_json"))
	case "message_start", "message_delta", "message_stop", "ping", "error":
		return false
	}

	// Usage is per request, not just the first candidate, choice or tool.
	for _, candidate := range streamArrayItems(root.Get("candidates")) {
		for _, part := range streamArrayItems(candidate.Get("content.parts")) {
			if nonEmptyJSONString(part.Get("text")) ||
				nonEmptyJSONString(part.Get("functionCall.name")) ||
				nonEmptyJSONString(part.Get("inlineData.data")) ||
				nonEmptyJSONString(part.Get("executableCode.code")) ||
				nonEmptyJSONString(part.Get("codeExecutionResult.outcome")) ||
				nonEmptyJSONString(part.Get("codeExecutionResult.output")) {
				return true
			}
		}
	}

	for _, choice := range streamArrayItems(root.Get("choices")) {
		delta := choice.Get("delta")
		if nonEmptyJSONString(delta.Get("content")) ||
			nonEmptyJSONString(delta.Get("reasoning_content")) ||
			nonEmptyJSONString(delta.Get("reasoning")) ||
			nonEmptyJSONString(delta.Get("refusal")) ||
			nonEmptyJSONString(delta.Get("audio.transcript")) ||
			nonEmptyJSONString(delta.Get("audio.data")) ||
			nonEmptyJSONString(delta.Get("function_call.name")) ||
			nonEmptyJSONString(delta.Get("function_call.arguments")) {
			return true
		}
		for _, call := range streamArrayItems(delta.Get("tool_calls")) {
			if nonEmptyJSONString(call.Get("function.name")) || nonEmptyJSONString(call.Get("function.arguments")) ||
				nonEmptyJSONString(call.Get("custom.name")) || nonEmptyJSONString(call.Get("custom.input")) {
				return true
			}
		}
	}
	return false
}

// gjson.Array also wraps a single object as an array. Only walk actual
// protocol lists; malformed placeholders must not start the clock.
func streamArrayItems(value gjson.Result) []gjson.Result {
	if !value.IsArray() {
		return nil
	}
	return value.Array()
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
