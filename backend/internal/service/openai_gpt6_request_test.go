package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGPT63WireContract(t *testing.T) {
	const dated = "gpt-6.3-astra-2026-12-11"
	for _, body := range []string{
		`{"reasoning":{"effort":"none"}}`, `{"reasoning_effort":"minimal"}`,
		`{"output_config":{"effort":"none"}}`, `{"thinking":{"type":"disabled"}}`,
		`{"model":"openai/GPT_6.3_ASTRA_NONE"}`,
	} {
		_, err := normalizeGPT6Outbound([]byte(body), dated, "public", false)
		require.ErrorContains(t, err, "does not support reasoning effort")
	}
	// Follow-up frames can omit model. The resolved session model governs them.
	body := []byte(`{"type":"response.create","reasoning":{"effort":"disabled","mode":"pro","experimental":{"persistent":{"deadline":"24h"}}},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}],"temperature":0.5,"top_p":0.9,"logprobs":true,"top_logprobs":2,"include":["message.output_text.logprobs","reasoning.encrypted_content","message.output_text.logprobs"]}`)
	out, err := normalizeGPT6Outbound(body, dated, "public", false)
	require.NoError(t, err)
	require.JSONEq(t, `{"type":"response.create","reasoning":{"effort":"disabled","mode":"pro","experimental":{"persistent":{"deadline":"24h"}}},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}],"include":["reasoning.encrypted_content"]}`, string(out))
	again, err := normalizeGPT6Outbound(out, dated, "public", false)
	require.NoError(t, err)
	require.Equal(t, out, again)
	for _, other := range []string{"gpt-4o", "gpt-6.3-astra-preview", "custom-model"} {
		untouched, err := normalizeGPT6Outbound(body, other, "public", false)
		require.NoError(t, err)
		require.Equal(t, body, untouched)
	}
}

func TestGPT63WireToolsAndEffortSuffix(t *testing.T) {
	const model = "gpt-6.3-astra"
	for _, body := range []string{`{"tools":[{"type":"function"}]}`, `{"functions":[{"name":"ping"}]}`} {
		_, err := normalizeGPT6Outbound([]byte(body), model, "public", true)
		require.ErrorContains(t, err, "requires Responses for tool calls")
		out, err := normalizeGPT6Outbound([]byte(body), model, "public", false)
		require.NoError(t, err)
		require.Equal(t, body, string(out))
	}
	out, err := normalizeGPT6Outbound([]byte(`{"input":"hi"}`), model, model+"-max", false)
	require.NoError(t, err)
	require.JSONEq(t, `{"input":"hi","reasoning":{"effort":"max"}}`, string(out))
	out, err = normalizeGPT6Outbound([]byte(`{"reasoning_effort":"low","temperature":0.3}`), model, model+"-max", true)
	require.NoError(t, err)
	require.JSONEq(t, `{"reasoning_effort":"low"}`, string(out))
}
