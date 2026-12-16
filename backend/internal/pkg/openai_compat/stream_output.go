package openai_compat

import "github.com/tidwall/gjson"

// ResponsesEventCarriesOutput is the first-token rule for both SSE and WS.
// Lifecycle markers, annotations and final snapshots can be forwarded before
// any generated delta arrives. A space is output, an empty placeholder is not.
func ResponsesEventCarriesOutput(eventType string, payload []byte) bool {
	switch eventType {
	case "response.output_text.delta", "response.refusal.delta",
		"response.reasoning_text.delta", "response.reasoning_summary_text.delta",
		"response.function_call_arguments.delta", "response.custom_tool_call_input.delta",
		"response.mcp_call_arguments.delta", "response.code_interpreter_call_code.delta",
		"response.audio.delta", "response.audio_transcript.delta",
		"response.output_audio.delta", "response.output_audio_transcript.delta":
		delta := gjson.GetBytes(payload, "delta")
		return delta.Type == gjson.String && delta.Str != "" && gjson.ValidBytes(payload)
	default:
		return false
	}
}
