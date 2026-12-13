//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGPT63CompatHTTPRejectsDisabledReasoning(t *testing.T) {
	const model = "gpt-6.3-astra"
	for _, protocol := range []string{"chat", "responses", "messages"} {
		for _, effort := range []string{"none", "minimal"} {
			t.Run(protocol+"_"+effort, func(t *testing.T) {
				var body string
				switch protocol {
				case "chat":
					body = fmt.Sprintf(`{"model":"public","reasoning_effort":%q,"messages":[{"role":"user","content":"hi"}]}`, effort)
				case "responses":
					body = fmt.Sprintf(`{"model":"public","reasoning":{"effort":%q},"input":"hi"}`, effort)
				case "messages":
					body = fmt.Sprintf(`{"model":"public","output_config":{"effort":%q},"messages":[{"role":"user","content":"hi"}],"max_tokens":100}`, effort)
				}
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/"+protocol, strings.NewReader(body))
				account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"public": model}}}
				svc := &OpenAIGatewayService{cfg: &config.Config{}}
				var err error
				switch protocol {
				case "chat":
					_, err = svc.forwardAsRawChatCompletions(context.Background(), c, account, []byte(body), "")
				case "responses":
					_, err = svc.forwardResponsesViaRawChatCompletions(context.Background(), c, account, []byte(body), time.Now())
				case "messages":
					_, err = svc.forwardAnthropicViaRawChatCompletions(context.Background(), c, account, []byte(body), "")
				}
				require.ErrorContains(t, err, "does not support reasoning effort")
				require.Equal(t, http.StatusBadRequest, recorder.Code)
			})
		}
	}
}

func TestGPT63NativeResponsesOutbound(t *testing.T) {
	const dated = "gpt-6.3-astra-2026-12-11"
	for _, route := range []string{"native", "relay", "passthrough"} {
		for _, effort := range []string{"none", "minimal", "high", "disabled"} {
			t.Run(route+"/"+effort, func(t *testing.T) {
				account := rawChatCompletionsTestAccount()
				model := dated
				switch route {
				case "native":
					account.Credentials["base_url"] = "https://api.openai.com"
				case "relay":
					model = "public"
					account.Credentials["model_mapping"] = map[string]any{model: dated}
				case "passthrough":
					account.Extra = map[string]any{"openai_passthrough": true}
				}
				body := []byte(fmt.Sprintf(`{"model":%q,"input":"hi","reasoning":{"effort":%q},"temperature":0.4,"top_p":0.8,"logprobs":true,"top_logprobs":2,"include":["message.output_text.logprobs","reasoning.encrypted_content"]}`, model, effort))
				capture := &httpUpstreamRecorder{err: errors.New("capture outbound request")}
				gateway := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: capture}
				request := gpt63TestContext("/v1/responses", body)
				_, err := gateway.Forward(context.Background(), request, account, body)
				if effort == "none" || effort == "minimal" {
					require.Empty(t, capture.requests)
					require.ErrorContains(t, err, "does not support reasoning effort")
					require.Equal(t, http.StatusBadRequest, request.Writer.Status())
					return
				}
				require.NotNil(t, capture.lastReq)
				var outbound map[string]any
				require.NoError(t, json.Unmarshal(capture.lastBody, &outbound))
				require.Equal(t, dated, outbound["model"])
				require.Equal(t, effort, outbound["reasoning"].(map[string]any)["effort"])
				require.Equal(t, []any{"reasoning.encrypted_content"}, outbound["include"])
				for _, key := range []string{"temperature", "top_p", "logprobs", "top_logprobs"} {
					require.NotContains(t, outbound, key)
				}
			})
		}
	}
}

func TestGPT63ResponsesToChatDropsSamplingAfterMapping(t *testing.T) {
	account := passthroughArgsFallbackAccount()
	account.Credentials["model_mapping"] = map[string]any{"public": "gpt-6.3-astra"}
	body := []byte(`{"model":"public","input":"hi","temperature":0.3,"top_p":0.8,"reasoning":{"effort":"max"}}`)
	captured := &httpUpstreamRecorder{err: errors.New("capture outbound request")}
	svc := &OpenAIGatewayService{cfg: passthroughArgsTestConfig(), httpUpstream: captured}
	_, err := svc.forwardResponsesViaRawChatCompletions(context.Background(), gpt63TestContext("/v1/responses", body), account, body, time.Now())
	require.Error(t, err)
	var outbound map[string]any
	require.NoError(t, json.Unmarshal(captured.lastBody, &outbound))
	require.Equal(t, "gpt-6.3-astra", outbound["model"])
	require.Equal(t, "max", outbound["reasoning_effort"])
	require.NotContains(t, outbound, "temperature")
	require.NotContains(t, outbound, "top_p")
}

func TestGPT63ChatFallbackRejectsToolCalls(t *testing.T) {
	const model = "gpt-6.3-astra"
	for _, body := range []string{
		`{"model":"public","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","function":{"name":"ping","parameters":{"type":"object","properties":{}}}}]}`,
		`{"model":"public","messages":[{"role":"user","content":"hi"}],"functions":[{"name":"ping","parameters":{"type":"object","properties":{}}}]}`,
	} {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
		account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"public": model}}}
		svc := &OpenAIGatewayService{cfg: &config.Config{}}
		_, err := svc.forwardAsRawChatCompletions(context.Background(), c, account, []byte(body), "")
		require.ErrorContains(t, err, "requires Responses for tool calls")
		require.Equal(t, http.StatusBadRequest, recorder.Code)
	}
}

func gpt63TestContext(path string, body []byte) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body)))
	c.Request.Header.Set("Content-Type", "application/json")
	return c
}

func TestGPT63PinnedModelMappingAndEffort(t *testing.T) {
	const dated = "gpt-6.3-astra-2026-12-11"
	for _, kind := range []string{AccountTypeAPIKey, AccountTypeOAuth} {
		account := &Account{Platform: PlatformOpenAI, Type: kind}
		require.Equal(t, dated, normalizeOpenAIModelForUpstream(account, dated))
		require.Equal(t, dated, NormalizeOpenAICompatRequestedModel("openai/GPT_6.3_ASTRA_2026_12_11"))
		require.Equal(t, "gpt-6.3-astra", normalizeKnownOpenAICodexModel(dated))
		require.True(t, shouldAutoInjectPromptCacheKeyForCompat(dated))
	}
	req := &apicompat.AnthropicRequest{Model: "openai/GPT_6.3_ASTRA_MAX"}
	applyOpenAICompatModelNormalization(req)
	require.Equal(t, "gpt-6.3-astra", req.Model)
	require.Equal(t, "max", req.OutputConfig.Effort)
	req = &apicompat.AnthropicRequest{Model: dated}
	applyOpenAICompatModelNormalization(req)
	require.Equal(t, dated, req.Model)
	require.Nil(t, req.OutputConfig)
}

func TestGPT63CatalogPreservesCapabilitiesAndAlias(t *testing.T) {
	const model = "gpt-6.3-astra"
	body := convertOpenAIModelListToCodexManifest([]byte(`{"data":[{"id":"gpt-6.3-astra"}]}`))
	completed, err := adjustAPIKeyCodexModelsManifest(body)
	require.NoError(t, err)
	require.Equal(t, int64(1), gjson.GetBytes(completed, "models.#").Int())
	entry := gjson.GetBytes(completed, "models.0")
	require.Equal(t, int64(272000), entry.Get("context_window").Int())
	require.Equal(t, int64(872000), entry.Get("max_context_window").Int())
	require.Equal(t, "low", entry.Get("default_reasoning_level").String())
	require.Equal(t, "persistent", entry.Get("supported_reasoning_levels.6.effort").String())
	require.Equal(t, "priority", entry.Get("service_tiers.0.id").String())
	require.Equal(t, "false", entry.Get("use_responses_lite").Raw)
	require.JSONEq(t, `["text","image"]`, entry.Get("input_modalities").Raw)
	for _, template := range []string{"", openai.CodexBaseInstructionsForModel("gpt-5.5"), "mine"} {
		data, err := json.Marshal(map[string]any{"models": []any{map[string]any{"slug": model, "input_modalities": []string{"text", "image", "audio"}, "model_messages": map[string]any{"custom": true, "instructions_template": template}}}})
		require.NoError(t, err)
		adjusted, err := adjustAPIKeyCodexModelsManifest(data)
		require.NoError(t, err)
		account := rawChatCompletionsTestAccount()
		account.Credentials["model_mapping"] = map[string]any{"public": model}
		projected, err := projectCodexModelsManifestForAccount(adjusted, account)
		require.NoError(t, err)
		entry := gjson.GetBytes(projected, "models.0")
		require.Equal(t, "public", entry.Get("slug").String())
		require.Equal(t, "audio", entry.Get("input_modalities.2").String())
		require.True(t, entry.Get("model_messages.custom").Bool())
		if template != "mine" {
			template = openai.CodexBaseInstructionsForModel(model)
		}
		require.Equal(t, template, entry.Get("model_messages.instructions_template").String())
	}
}
