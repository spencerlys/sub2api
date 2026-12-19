package service

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// Request shapes the Messages API answers with 400 invalid_request_error.
//
// Anthropic would reject these anyway, so answering them locally changes
// nothing for the client (same status, type and wording), but the OAuth account
// never sends a request the real Claude Code CLI would not send. Third-party
// clients and test kits are the usual source: unknown top-level fields,
// sampling parameters on models that dropped them, assistant prefill.

const (
	betaThinkingDisplayUpdates = "thinking-display-updates-2026-08-18"
	betaCompact                = "compact-2026-01-12"
)

// anthropicMessagesBodyFields lists the top-level request fields the Messages
// API accepts: the official Go SDK v2.25.0 BetaMessageNewParams, plus stream
// (set by the SDK method) and the sampling fields older API versions accept.
// Fields that need a beta stay listed; the beta sanitizer handles those.
var anthropicMessagesBodyFields = map[string]struct{}{
	"model": {}, "messages": {}, "max_tokens": {}, "system": {}, "metadata": {},
	"stop_sequences": {}, "stream": {}, "temperature": {}, "top_p": {}, "top_k": {},
	"tools": {}, "tool_choice": {}, "thinking": {}, "service_tier": {},
	"container": {}, "mcp_servers": {}, "context_management": {},
	"output_config": {}, "output_format": {}, "inference_geo": {}, "speed": {},
	"fallbacks": {}, "fallback_credit_token": {}, "cache_control": {},
	"diagnostics": {}, "thread": {}, "compaction": {}, "billing_policy": {},
}

// anthropicContextEditTypes are the context_management edit types accepted
// without the compact beta.
var anthropicContextEditTypes = []string{"clear_thinking_20251015", "clear_tool_uses_20250919"}

// anthropicRequestShapeError returns Anthropic's 400 message for a request it
// is known to reject, or "". model is the ID sent upstream. Shape checks
// (unknown fields, beta-gated values) apply only to mimicked third-party
// clients: a real Claude Code client may use fields with its own betas.
// finalBeta is the anthropic-beta header the request would be sent with.
func anthropicRequestShapeError(body []byte, model string, mimic bool, finalBeta string) string {
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return ""
	}

	if mimic {
		var unknown string
		root.ForEach(func(key, _ gjson.Result) bool {
			if _, ok := anthropicMessagesBodyFields[key.String()]; !ok {
				unknown = key.String()
				return false
			}
			return true
		})
		if unknown != "" {
			return fmt.Sprintf("%s: Extra inputs are not permitted", unknown)
		}
	}

	if t := root.Get("temperature"); t.Exists() && t.Type != gjson.Null {
		if t.Type != gjson.Number {
			return "temperature: Input should be a valid number"
		}
		if t.Float() < 0 || t.Float() > 1 {
			return "temperature: range: 0..1"
		}
	}

	if sp := root.Get("speed"); sp.Type == gjson.String && sp.String() != "fast" && sp.String() != "standard" {
		return fmt.Sprintf("speed: Input should be 'fast' or 'standard', got '%s'", sp.String())
	}

	if mimic {
		if d := root.Get("thinking.display"); d.Exists() {
			v := d.String()
			allowed := v == "summarized" || v == "omitted" ||
				(v == "updates" && containsBetaToken(finalBeta, betaThinkingDisplayUpdates))
			if !allowed {
				thinkingType := root.Get("thinking.type").String()
				if thinkingType == "" {
					thinkingType = "adaptive"
				}
				return fmt.Sprintf("thinking.%s.display: Input should be 'summarized', 'omitted'", thinkingType)
			}
		}
		if edits := root.Get("context_management.edits"); edits.IsArray() {
			compactAllowed := containsBetaToken(finalBeta, betaCompact)
			msg := ""
			for i, edit := range edits.Array() {
				editType := edit.Get("type").String()
				if isKnownContextEditType(editType) || (compactAllowed && editType == "compact_20260112") {
					continue
				}
				msg = fmt.Sprintf("context_management.edits.%d: Input tag '%s' found using 'type' does not match any of the expected tags: '%s'",
					i, editType, strings.Join(anthropicContextEditTypes, "', '"))
				break
			}
			if msg != "" {
				return msg
			}
		}
	}

	if limit := claude.MaxOutputTokensLimit(model); limit > 0 {
		if mt := root.Get("max_tokens"); mt.Type == gjson.Number && mt.Int() > int64(limit) {
			return fmt.Sprintf("max_tokens: %d > %d, which is the maximum allowed number of output tokens for %s",
				mt.Int(), limit, claude.NormalizeModelIDForRules(model))
		}
	}

	if claude.SamplingParamsRemoved(model) {
		if t := root.Get("temperature"); t.Type == gjson.Number && t.Float() != 1 {
			return "`temperature` is deprecated for this model."
		}
		if k := root.Get("top_k"); k.Exists() && k.Type != gjson.Null {
			return "`top_k` is deprecated for this model."
		}
	}

	if claude.AssistantPrefillRemoved(model) && endsWithAssistantPrefill(root, body) {
		return "This model does not support assistant message prefill. The conversation must end with a user message."
	}
	return ""
}

func isKnownContextEditType(t string) bool {
	for _, known := range anthropicContextEditTypes {
		if t == known {
			return true
		}
	}
	return false
}

// endsWithAssistantPrefill reports a final assistant turn that ends in text:
// a classic prefill. A final assistant turn ending in a server tool block is a
// pause_turn continuation, which the API accepts.
func endsWithAssistantPrefill(root gjson.Result, body []byte) bool {
	if bytes.Contains(body, []byte("fallback_has_prefill_claim")) {
		return false
	}
	msgs := root.Get("messages")
	if !msgs.IsArray() {
		return false
	}
	arr := msgs.Array()
	if len(arr) == 0 {
		return false
	}
	last := arr[len(arr)-1]
	if last.Get("role").String() != "assistant" {
		return false
	}
	content := last.Get("content")
	if content.Type == gjson.String {
		return strings.TrimSpace(content.String()) != ""
	}
	if !content.IsArray() {
		return false
	}
	blocks := content.Array()
	if len(blocks) == 0 {
		return false
	}
	return blocks[len(blocks)-1].Get("type").String() == "text"
}

// detectClaudeCodeClient reports a real Claude Code client: claude-cli UA with
// metadata.user_id, the validator's context flag, or proxied CC traffic that
// keeps the billing attribution block.
func detectClaudeCodeClient(ctx context.Context, c *gin.Context, parsed *ParsedRequest, body []byte) bool {
	var ua string
	if c != nil {
		ua = c.GetHeader("User-Agent")
	}
	if IsClaudeCodeClient(ctx) || isClaudeCodeClient(ua, parsed.MetadataUserID) {
		return true
	}
	return parsed.MetadataUserID != "" && systemHasBillingAttributionBlock(body)
}

// mimicFinalAnthropicBeta returns the anthropic-beta header a mimicked OAuth
// request for model would carry, using the same policy and override inputs as
// buildUpstreamRequest.
func (s *GatewayService) mimicFinalAnthropicBeta(ctx context.Context, c *gin.Context, account *Account, model string, body []byte) string {
	if beta, ok := account.HeaderOverrideValue("anthropic-beta"); ok {
		return beta
	}
	clientHeaders := http.Header{}
	if c != nil && c.Request != nil {
		clientHeaders = c.Request.Header
	}
	policyFilterSet, policyPassSet := s.getBetaPolicySets(ctx, c, account, model)
	passBetas := policyPassBetas(getHeaderRaw(clientHeaders, "anthropic-beta"), c != nil && c.GetBool(longContextRequestedKey), policyPassSet)
	beta, _ := s.computeFinalAnthropicBeta("oauth", true, model, clientHeaders, body, mergeDropSets(policyFilterSet), passBetas)
	return beta
}

// KnownInvalidRequestError is a request answered locally with the 400
// Anthropic would have returned. The handler writes it without failover.
type KnownInvalidRequestError struct {
	Message string
}

func (e *KnownInvalidRequestError) Error() string { return e.Message }

// rejectKnownInvalidAnthropicRequest returns a *KnownInvalidRequestError for a
// request an OAuth account would otherwise send upstream only to be rejected.
func (s *GatewayService) rejectKnownInvalidAnthropicRequest(ctx context.Context, c *gin.Context, account *Account, parsed *ParsedRequest, model string) error {
	if account == nil || account.Platform != PlatformAnthropic || !account.IsOAuth() || parsed == nil {
		return nil
	}
	body := parsed.Body.Bytes()
	mimic := !detectClaudeCodeClient(ctx, c, parsed, body)
	finalBeta := ""
	if mimic {
		finalBeta = s.mimicFinalAnthropicBeta(ctx, c, account, model, body)
	}
	if msg := anthropicRequestShapeError(body, model, mimic, finalBeta); msg != "" {
		return &KnownInvalidRequestError{Message: msg}
	}
	return nil
}
