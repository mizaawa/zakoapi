//go:build unit

package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Codex OAuth used to delete the call_id of video_read items (Wei-Shaw/sub2api#9377),
// so a client-executed read could never be paired with its frames.
func TestFilterCodexInputKeepsVideoReadIDsVerbatim(t *testing.T) {
	call := map[string]any{"type": "video_read_call", "id": "vrc_123", "call_id": "call_123", "execution": "client", "video_id": "checkout", "status": "completed"}
	output := map[string]any{"type": "video_read_call_output", "call_id": "call_123", "execution": "client", "status": "completed", "output": "Media unavailable"}
	meta := map[string]any{"type": "video_metadata_call", "id": "vmc_1", "call_id": "call_meta", "execution": "client", "video_id": "checkout"}
	longCallID := "call_0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123"
	long := map[string]any{"type": "video_read_call_output", "call_id": longCallID, "execution": "client", "output": "x"}
	for _, opts := range []codexInputFilterOptions{{}, {PreserveReferences: true}, {PreserveCallIDs: true}, {PreserveReferences: true, PreserveCallIDs: true}} {
		got := filterCodexInputWithOptions([]any{call, output, meta, long}, opts)
		require.Len(t, got, 4)
		require.Equal(t, call, got[0], "%+v", opts)
		require.Equal(t, output, got[1], "%+v", opts)
		require.Equal(t, meta, got[2], "%+v", opts)
		require.Equal(t, longCallID, got[3].(map[string]any)["call_id"], "%+v", opts)
	}
}

func TestVideoCallItemsCountAsToolContinuation(t *testing.T) {
	for _, typ := range []string{"video_metadata_call", "video_read_call"} {
		require.True(t, isCodexToolCallContextItemType(typ), typ)
		require.True(t, isCodexToolCallOutputItemType(typ+"_output"), typ)
		require.True(t, isCodexVideoCallItemType(typ), typ)
		require.True(t, isCodexVideoCallItemType(typ+"_output"), typ)
	}
	require.False(t, isCodexVideoCallItemType("function_call"))
	validation := ValidateFunctionCallOutputContext(map[string]any{"input": []any{
		map[string]any{"type": "video_read_call", "call_id": "call_read"},
		map[string]any{"type": "video_read_call_output", "call_id": "call_read"},
	}})
	require.True(t, validation.HasFunctionCallOutput)
	require.True(t, validation.HasToolCallContext)
}

func TestResponsesLiteKeepsVideoReadTool(t *testing.T) {
	body := []byte(`{"model":"gpt-6.3-astra","tools":[{"type":"video_read","execution":"server"},{"type":"function","name":"f","parameters":{}}],"input":"hi"}`)
	out, _, err := normalizeOpenAIResponsesLiteToolsPayload(body)
	require.NoError(t, err)
	require.JSONEq(t, `{"type":"video_read","execution":"server"}`, gjson.GetBytes(out, "tools.0").Raw)
	_, _, err = normalizeOpenAIResponsesLiteToolsPayload([]byte(`{"tools":[{"type":"web_search"}],"input":"hi"}`))
	require.Error(t, err, "other hosted tools stay rejected on Lite")
}

func TestOpenAIResponsesBodyHasVideoInput(t *testing.T) {
	for name, body := range map[string]string{
		"tool":      `{"tools":[{"type":"video_read","execution":"server"}],"input":"hi"}`,
		"reference": `{"input":[{"role":"user","content":[{"type":"input_video_reference","execution":"server","file_id":"file-1"}]}]}`,
		"replay":    `{"input":[{"type":"video_read_call_output","call_id":"c","output":"x"}]}`,
	} {
		require.True(t, openAIResponsesBodyHasVideoInput([]byte(body)), name)
	}
	for name, body := range map[string]string{
		"text":         `{"input":"describe this video please"}`,
		"image":        `{"input":[{"role":"user","content":[{"type":"input_image","image_url":"https://x/video.png"}]}]}`,
		"other tool":   `{"tools":[{"type":"function","name":"video_read"}],"input":"hi"}`,
		"string input": `{"input":"video"}`,
	} {
		require.False(t, openAIResponsesBodyHasVideoInput([]byte(body)), name)
	}
}

func TestOpenAIWSReplayCollectorKeepsFullVideoTurn(t *testing.T) {
	const reasoning = `{"type":"reasoning","id":"rs_1","summary":[],"encrypted_content":"opaque"}`
	const read = `{"type":"video_read_call","id":"vrc_2","call_id":"call_read","video_id":"clip","start_seconds":0,"end_seconds":1,"status":"completed"}`
	var collector openAIWSToolCallReplayCollector
	collector.AddEvent("response.output_item.done", []byte(`{"item":`+reasoning+`}`))
	collector.AddEvent("response.output_item.done", []byte(`{"item":`+read+`}`))
	collector.AddEvent("response.completed", []byte(`{"response":{"output":[`+reasoning+`,`+read+`]}}`))
	items := collector.Items()
	require.Len(t, items, 2, "a video turn replays everything once, in order")
	require.JSONEq(t, reasoning, string(items[0]))
	require.Equal(t, "client", gjson.GetBytes(items[1], "execution").String(), "a client read gains execution on replay")
	require.Equal(t, "call_read", gjson.GetBytes(items[1], "call_id").String())

	const hosted = `{"type":"video_read_call","id":"vrc_3","call_id":"call_hosted","execution":"server","file_id":"file_1","status":"completed"}`
	var server openAIWSToolCallReplayCollector
	server.AddEvent("response.completed", []byte(`{"response":{"output":[`+hosted+`]}}`))
	require.Equal(t, []json.RawMessage{json.RawMessage(hosted)}, server.Items(), "hosted reads are replayed verbatim")

	const fn = `{"type":"function_call","id":"fc_1","call_id":"call_fn","name":"f","arguments":"{}"}`
	var plain openAIWSToolCallReplayCollector
	plain.AddEvent("response.completed", []byte(`{"response":{"output":[`+reasoning+`,`+fn+`]}}`))
	require.Equal(t, []json.RawMessage{json.RawMessage(fn)}, plain.Items(), "non-video turns keep replaying only tool calls")
}

// Astra bills video frames and audio as ordinary input tokens: the gateway must
// charge the reported totals at the text rates and never treat a read as a
// per-call video generation.
func TestAstraVideoReadUsageBillsAsInputTokens(t *testing.T) {
	usage, ok := openAIUsageFromGJSON(gjson.Parse(`{"input_tokens":4816,"output_tokens":120,
		"input_tokens_details":{"cached_tokens":0,"image_tokens":1616,"audio_tokens":1200},
		"output_tokens_details":{"reasoning_tokens":40}}`))
	require.True(t, ok)
	require.Equal(t, 4816, usage.InputTokens, "frames and audio are already inside input_tokens")
	require.Equal(t, 1616, usage.ImageInputTokens)
	require.Equal(t, 120, usage.OutputTokens)

	result := &OpenAIForwardResult{Model: "gpt-6.3-astra", Usage: usage}
	require.False(t, isVideoUsageResult(result), "a video read is not a video generation")

	pricing := &ModelPricing{InputPricePerToken: 8e-6, OutputPricePerToken: 4e-5}
	svc := &BillingService{}
	cost := svc.computeTokenBreakdown(pricing, UsageTokens{
		InputTokens: usage.InputTokens, OutputTokens: usage.OutputTokens, ImageInputTokens: usage.ImageInputTokens,
	}, 1, "", false)
	require.InDelta(t, float64(4816)*8e-6, cost.InputCost+cost.ImageInputCost, 1e-12, "image share falls back to the input rate")
	require.InDelta(t, float64(120)*4e-5, cost.OutputCost, 1e-12)
}
