//go:build unit

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	coderws "github.com/coder/websocket"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func modelAuditUpstreamResponse(contentType, body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestCustomResponseModelAuditBypass(t *testing.T) {
	const jsonBody = `{"model":"runtime","id":9007199254740993,"content":[{"model":"leave-alone"}]}`
	const responsesFrame = ": ping\r\nid: 42\r\nevent: response.completed\r\ndata: {\"response\":{\r\ndata:\t\"model\":\"runtime\",\"usage\":{\"input_tokens\":3}}}\r\n\r\ndata: [DONE]\r\n\r\n"
	for _, tc := range []struct {
		name, endpoint, contentType, wire string
		stream                            bool
	}{
		{"responses", customResponsesEndpoint, "application/json", jsonBody, false},
		{"chat", customChatCompletionsEndpoint, "application/json", jsonBody, false},
		{"messages", customMessagesEndpoint, "application/json", jsonBody, false},
		{"responses-stream", customResponsesEndpoint, "text/event-stream", responsesFrame, true},
		{"chat-stream", customChatCompletionsEndpoint, "text/event-stream", "data: " + jsonBody + "\n\ndata: [DONE]\n\n", true},
		{"messages-stream", customMessagesEndpoint, "text/event-stream", "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"model\":\"runtime\"}}\n\n", true},
		{"buffered-sse", customResponsesEndpoint, "text/event-stream", responsesFrame, false},
		{"stream-json", customMessagesEndpoint, "application/json", jsonBody, true},
	} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/enabled=%t", tc.name, enabled), func(t *testing.T) {
				body := []byte(fmt.Sprintf(`{"model":"channel","stream":%t,"messages":[],"input":"test"}`, tc.stream))
				upstream := &httpUpstreamRecorder{resp: modelAuditUpstreamResponse(tc.contentType, tc.wire)}
				svc := customTransparentTestService(upstream)
				svc.settingService = newResponseModelAuditTestSettingService(enabled)
				account := customTransparentTestAccount()
				account.Credentials["model_mapping"] = map[string]any{"channel": "routed"}
				c, recorder := customTransparentTestContext(tc.endpoint, body)
				ctx := WithRequestedPublicModel(c.Request.Context(), "public")
				c.Request = c.Request.WithContext(ctx)
				var result *OpenAIForwardResult
				var err error
				switch tc.endpoint {
				case customResponsesEndpoint:
					result, err = svc.Forward(ctx, c, account, body)
				case customChatCompletionsEndpoint:
					result, err = svc.ForwardAsChatCompletions(ctx, c, account, body, "", "")
				case customMessagesEndpoint:
					result, err = svc.ForwardAsAnthropic(ctx, c, account, body, "", "")
				}
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, "routed", gjson.GetBytes(upstream.lastBody, "model").String())
				require.Equal(t, "runtime", result.UpstreamResponseModel)
				want := tc.wire
				if enabled {
					want = strings.ReplaceAll(want, `"runtime"`, `"public"`)
				}
				require.Equal(t, want, recorder.Body.String())
			})
		}
	}
}

func TestGeminiResponseModelAuditBypassWithoutMapping(t *testing.T) {
	const body = `{"modelVersion":"gemini-001","candidates":[{"content":{"parts":[{"text":"hello"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":1,"candidatesTokenCount":1}}`
	for _, enabled := range []bool{false, true} {
		for _, mode := range []string{"json", "sse", "antigravity-sse", "antigravity-buffered"} {
			t.Run(fmt.Sprintf("%s/enabled=%t", mode, enabled), func(t *testing.T) {
				c, recorder := customTransparentTestContext("/v1beta/models/gemini:generateContent", nil)
				settings := newResponseModelAuditTestSettingService(enabled)
				gemini := &GeminiMessagesCompatService{settingService: settings, cfg: &config.Config{}}
				ag := &AntigravityGatewayService{settingService: settings}
				model := downstreamResponseModelSeed(c.Request.Context(), settings, "gemini")
				payload := body
				if strings.HasPrefix(mode, "antigravity-") {
					payload = `{"response":` + body + `}`
				}
				resp := modelAuditUpstreamResponse("text/event-stream", "data: "+payload+"\n\n")
				var err error
				switch mode {
				case "json":
					_, err = gemini.handleNativeNonStreamingResponse(c, modelAuditUpstreamResponse("application/json", body), false, model)
				case "sse":
					_, err = gemini.handleNativeStreamingResponse(c, resp, time.Now(), false, model)
				case "antigravity-sse":
					_, err = ag.handleGeminiStreamingResponse(c, resp, time.Now(), model)
				case "antigravity-buffered":
					_, err = ag.handleGeminiStreamToNonStreaming(c, resp, time.Now(), model)
				}
				require.NoError(t, err)
				require.Equal(t, "gemini-001", observedUpstreamResponseModel(c))
				want := "gemini-001"
				if enabled {
					want = "gemini"
				}
				require.Contains(t, recorder.Body.String(), `"modelVersion":"`+want+`"`)
			})
		}
	}
}

func TestAPIKeyImageResponseModelAuditBypass(t *testing.T) {
	const body = `{"model":"runtime-image","data":[{"b64_json":"YWJj"}]}`
	for _, enabled := range []bool{false, true} {
		for _, tc := range []struct{ name, wire string }{
			{"json", body},
			{"sse", "event: image_generation.completed\ndata: " + body + "\n\ndata: [DONE]\n\n"},
			{"multi-line", "id: 7\r\ndata: {\r\ndata: \"model\":\"runtime-image\"}\r\n\r\n"},
			{"json-fallback", "{\n  \"model\":\"runtime-image\"\n}\n"},
		} {
			t.Run(fmt.Sprintf("%s/enabled=%t", tc.name, enabled), func(t *testing.T) {
				c, recorder := customTransparentTestContext("/v1/images/generations", nil)
				svc := &OpenAIGatewayService{cfg: &config.Config{}, settingService: newResponseModelAuditTestSettingService(enabled)}
				model := downstreamResponseModelSeed(c.Request.Context(), svc.settingService, "public")
				var err error
				if tc.name == "json" {
					_, _, _, err = svc.handleOpenAIImagesNonStreamingResponse(modelAuditUpstreamResponse("application/json", tc.wire), c, model)
				} else {
					_, _, _, _, err = svc.handleOpenAIImagesStreamingResponse(modelAuditUpstreamResponse("text/event-stream", tc.wire), c, time.Now(), model)
				}
				require.NoError(t, err)
				want := tc.wire
				if enabled {
					want = strings.ReplaceAll(want, "runtime-image", "public")
				}
				require.Equal(t, want, recorder.Body.String())
			})
		}
	}
}

func TestImageStreamFirstOutputTiming(t *testing.T) {
	const metadata = ": ping\n\nevent: response.created\ndata: {\"type\":\"response.created\"}\n\n"
	const partial = `{"type":"image_generation.partial_image","b64_json":"YWJj"}`
	const completed = `{"type":"image_generation.completed","b64_json":"YWJj"}`
	const oauthPartial = `{"type":"response.image_generation_call.partial_image","partial_image_b64":"YWJj"}`
	const oauthCompleted = `{"type":"response.completed","response":{"output":[{"type":"image_generation_call","result":"YWJj"}]}}`
	for _, tc := range []struct {
		name, payload          string
		oauth, output, wantErr bool
		images                 int
	}{
		{"heartbeat and metadata", "[DONE]", false, false, false, 0},
		{"empty preview", `{"type":"image_edit.partial_image","b64_json":""}`, false, false, false, 0},
		{"preview only", partial, false, true, false, 0},
		{"complete image", completed, false, true, false, 1},
		{"OAuth metadata only", "[DONE]", true, false, true, 0},
		{"OAuth interrupted after preview", oauthPartial, true, true, true, 0},
		{"OAuth complete image", oauthCompleted, true, true, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := customTransparentTestContext("/v1/images/generations", nil)
			svc := &OpenAIGatewayService{cfg: &config.Config{}}
			resp := modelAuditUpstreamResponse("text/event-stream", metadata+"data: "+tc.payload+"\n\n")
			var images int
			var first *int
			var err error
			if tc.oauth {
				_, images, _, first, err = svc.handleOpenAIImagesOAuthStreamingResponse(resp, c, time.Now(), "b64_json", "image_generation", "image")
			} else {
				_, images, _, first, err = svc.handleOpenAIImagesStreamingResponse(resp, c, time.Now(), "image")
			}
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.output, first != nil)
			require.Equal(t, tc.images, images)
		})
	}
}

func TestMediaTaskResponseModelAuditBypassRetainsReceipt(t *testing.T) {
	const raw = `{"id":"task-1","status":"queued","model":"provider","data":{"model":"provider"}}`
	for _, enabled := range []bool{false, true} {
		ledger := &videoClipLedger{restored: MediaBillingReservation{
			TaskID: "task-1", Endpoint: GrokMediaEndpointVideosGenerations,
			Quote: MediaBillingQuote{
				Command: UsageBillingCommand{UserID: 1, APIKeyID: 2},
				Usage:   UsageLog{Model: "channel", RequestedModel: "public"},
			},
		}}
		svc := &OpenAIGatewayService{settingService: newResponseModelAuditTestSettingService(enabled), usageBillingRepo: ledger}
		result := &OpenAIForwardResult{BufferedResponseStatus: http.StatusOK, BufferedResponseBody: []byte(raw)}
		handled, name, err := svc.ReconcileMediaTaskWithModel(context.Background(), "task-1", 1, 2, result.BufferedResponseBody)
		require.NoError(t, err)
		require.True(t, handled)
		require.Equal(t, "public", name)
		c, recorder := customTransparentTestContext("/v1/videos/task-1", nil)
		c.Request = c.Request.WithContext(WithRequestedPublicModel(c.Request.Context(), name))
		require.True(t, svc.WriteBufferedGrokMediaResponse(c, result))
		want := raw
		if enabled {
			want = strings.ReplaceAll(raw, "provider", "public")
		}
		require.Equal(t, want, recorder.Body.String())
		require.Equal(t, raw, string(result.BufferedResponseBody))
		_, name, err = svc.ReconcileMediaTaskWithModel(context.Background(), "task-1", 1, 3, result.BufferedResponseBody)
		require.NoError(t, err)
		require.Empty(t, name)
	}
}

func TestAlphaSearchResponseModelAuditBypass(t *testing.T) {
	const response = `{"model":"provider","output":"provider"}`
	for _, enabled := range []bool{false, true} {
		body := []byte(`{"model":"gpt-5.6-sol","input":"test","commands":{"search_query":[{"q":"test"}]}}`)
		c, recorder := customTransparentTestContext("/v1/alpha/search", body)
		ctx := WithRequestedPublicModel(c.Request.Context(), "public")
		c.Request = c.Request.WithContext(ctx)
		upstream := &httpUpstreamRecorder{resp: modelAuditUpstreamResponse("application/json", response)}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream, settingService: newResponseModelAuditTestSettingService(enabled)}
		account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1,
			Credentials: map[string]any{"access_token": "test", "chatgpt_account_id": "test"}}
		_, err := svc.ForwardAlphaSearch(ctx, c, account, body)
		require.NoError(t, err)
		want := response
		if enabled {
			want = `{"model":"public","output":"provider"}`
		}
		require.Equal(t, want, recorder.Body.String())
	}
}

func TestLiveResponseModelAuditBypass(t *testing.T) {
	const raw = `{"session":{"model":"runtime"},"response":{"model":"runtime"},"item":{"model":"untouched"}}`
	for _, enabled := range []bool{false, true} {
		model := downstreamResponseModelSeed(context.Background(), newResponseModelAuditTestSettingService(enabled), "public")
		payload := []byte(raw)
		want := raw
		if enabled {
			want = strings.ReplaceAll(raw, "runtime", "public")
		}
		require.Equal(t, want, string(liveClientPayload(coderws.MessageText, payload, model)))
		require.Equal(t, raw, string(liveClientPayload(coderws.MessageBinary, payload, model)))
		require.Equal(t, raw, string(payload))
	}
}
