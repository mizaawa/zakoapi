package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Check the client selection against the *mapped* model before conversion
// loses fields, e.g. thinking.type or a local effort suffix. Persistent mode
// (disabled / experimental.persistent) is distinct from reasoning=none.
func validateGPT6Request(body []byte, model string, chatOnly bool) error {
	base := openai.VersionedGPT6ModelID(model)
	if base == "" {
		return nil
	}
	for _, path := range []string{"reasoning.effort", "reasoning_effort", "output_config.effort"} {
		if err := openai.ValidateGPT61ReasoningEffort(base, gjson.GetBytes(body, path).String()); err != nil {
			return err
		}
	}
	if gjson.GetBytes(body, "thinking.type").String() == "disabled" {
		if err := openai.ValidateGPT61ReasoningEffort(base, "none"); err != nil {
			return err
		}
	}
	if effort := gpt6ModelEffort(gjson.GetBytes(body, "model").String()); effort != "" {
		if err := openai.ValidateGPT61ReasoningEffort(base, effort); err != nil {
			return err
		}
	}
	if chatOnly && openai.RequiresResponsesForToolCalls(base) && hasDeclaredGatewayTools(body) {
		return fmt.Errorf("%s requires Responses for tool calls; this account only supports Chat Completions", base)
	}
	return nil
}

func isOpenAIGPT6EffortSuffix(suffix string) bool {
	switch suffix {
	case "none", "minimal", "low", "medium", "high", "xhigh", "max":
		return true
	default:
		return false
	}
}

func gpt6ModelEffort(model string) string {
	if base := openai.VersionedGPT6ModelID(model); base != "" {
		suffix, _ := strings.CutPrefix(openai.CanonicalizeOpenAIModelAliasSpelling(model), base+"-")
		if isOpenAIGPT6EffortSuffix(suffix) {
			return suffix
		}
	}
	return ""
}

// Operate on the final wire body. Do not reserialize input history or strip
// reasoning.mode, experimental.persistent, encrypted items or cache identity.
func normalizeGPT6Outbound(body []byte, model, requested string, chatOnly bool) ([]byte, error) {
	if openai.VersionedGPT6ModelID(model) == "" {
		return body, nil
	}
	out := body
	if effort := gpt6ModelEffort(requested); effort != "" {
		if err := openai.ValidateGPT61ReasoningEffort(model, effort); err != nil {
			return body, err
		}
		if !gjson.GetBytes(body, "reasoning.effort").Exists() && !gjson.GetBytes(body, "reasoning_effort").Exists() {
			path := "reasoning.effort"
			if chatOnly {
				path = "reasoning_effort"
			}
			var err error
			out, err = sjson.SetBytes(out, path, effort)
			if err != nil {
				return body, err
			}
		}
	}
	if err := validateGPT6Request(out, model, chatOnly); err != nil {
		return body, err
	}
	if openai.IsGPT61TerraModelSpelling(model) {
		return out, nil
	}
	for _, key := range []string{"temperature", "top_p", "top_logprobs", "logprobs"} {
		if gjson.GetBytes(out, key).Exists() {
			var err error
			out, err = sjson.DeleteBytes(out, key)
			if err != nil {
				return body, fmt.Errorf("remove GPT-6 sampling parameter %s: %w", key, err)
			}
		}
	}
	if include := gjson.GetBytes(out, "include"); include.IsArray() {
		items := include.Array()
		kept := make([]json.RawMessage, 0, len(items))
		for _, item := range items {
			if item.String() != "message.output_text.logprobs" {
				kept = append(kept, json.RawMessage(item.Raw))
			}
		}
		if len(kept) != len(items) {
			return sjson.SetBytes(out, "include", kept)
		}
	}
	return out, nil
}

// Inspect declarations, not user text or tool results. Responses clients can
// introduce tools from input items rather than the top-level tools array.
func hasDeclaredGatewayTools(body []byte) bool {
	if gjson.GetBytes(body, "tools.0").Exists() || gjson.GetBytes(body, "functions.0").Exists() {
		return true
	}
	input := gjson.GetBytes(body, "input")
	if !input.IsArray() {
		return false
	}
	found := false
	input.ForEach(func(_, item gjson.Result) bool {
		found = item.Get("type").String() == "additional_tools" && item.Get("tools.0").Exists()
		return !found
	})
	return found
}

// ToolRoute is request-local. The scheduler must retain group, model, price
// and credential constraints when trying the next eligible account.
type ToolRoute struct {
	model, dispatch string
	hasTools        bool
}

func NewToolRoute(body []byte, model string, mapping ChannelMappingResult, dispatch string, messages bool) ToolRoute {
	if mapping.Mapped {
		model = mapping.MappedModel
	}
	if messages {
		model = NormalizeOpenAICompatRequestedModel(model)
	}
	return ToolRoute{model: model, dispatch: dispatch, hasTools: hasDeclaredGatewayTools(body)}
}

func (r ToolRoute) NeedsDifferentAccount(account *Account) bool {
	if !r.hasTools || account == nil || account.Platform != PlatformOpenAI || account.Type != AccountTypeAPIKey || openai_compat.ShouldUseResponsesAPI(account.Extra) {
		return false
	}
	mapped := resolveOpenAIForwardModel(account, r.model, r.dispatch)
	return openai.RequiresResponsesForToolCalls(normalizeOpenAIModelForUpstream(account, mapped))
}
