package service

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/tidwall/gjson"
)

// Anthropic bills two per-request modifiers that are reported in usage rather
// than in the token counts (https://platform.claude.com/docs/en/about-claude/pricing):
//
//   - usage.server_tool_use.web_search_requests: $10 per 1,000 searches, on top
//     of token costs. Web fetch is free; code execution is not billed here.
//   - usage.inference_geo == "us" on Claude 4.6 and later: 1.1x on every token
//     category (input, output, cache writes, cache reads).
const (
	claudeWebSearchPricePerRequest = 10.0 / 1000
	claudeUSInferencePriceFactor   = 1.1
)

// mergeRawAnthropicServerUsage copies the billing modifiers out of a raw
// Anthropic usage object. Stream events carry cumulative values, so a reported
// value replaces the previous one instead of being added to it.
func mergeRawAnthropicServerUsage(node gjson.Result, dst *ClaudeUsage) {
	if dst == nil || !node.Exists() {
		return
	}
	if v := node.Get("server_tool_use.web_search_requests"); v.Exists() && v.Type == gjson.Number {
		dst.WebSearchRequests = max(int(v.Int()), 0)
	}
	if v := node.Get("inference_geo"); v.Exists() && v.Type == gjson.String {
		dst.InferenceGeo = strings.TrimSpace(v.String())
	}
}

// mergeTypedAnthropicServerUsage is mergeRawAnthropicServerUsage for usage
// already decoded into apicompat types.
func mergeTypedAnthropicServerUsage(src apicompat.AnthropicUsage, dst *ClaudeUsage) {
	if dst == nil {
		return
	}
	if src.ServerToolUse != nil && src.ServerToolUse.WebSearchRequests != nil {
		dst.WebSearchRequests = max(*src.ServerToolUse.WebSearchRequests, 0)
	}
	if geo := strings.TrimSpace(src.InferenceGeo); geo != "" {
		dst.InferenceGeo = geo
	}
}

// anthropicServerUsagePatch carries the billing modifiers through the
// map-based SSE usage patch used by the native Messages stream.
type anthropicServerUsagePatch struct {
	webSearchRequests    int
	hasWebSearchRequests bool
	inferenceGeo         string
}

func (p *anthropicServerUsagePatch) read(usageObj map[string]any) {
	if p == nil {
		return
	}
	if serverToolUse, ok := usageObj["server_tool_use"].(map[string]any); ok {
		if v, ok := parseSSEUsageInt(serverToolUse["web_search_requests"]); ok {
			p.webSearchRequests = max(v, 0)
			p.hasWebSearchRequests = true
		}
	}
	if geo, ok := usageObj["inference_geo"].(string); ok {
		p.inferenceGeo = strings.TrimSpace(geo)
	}
}

func (p *anthropicServerUsagePatch) apply(usage *ClaudeUsage) {
	if p == nil || usage == nil {
		return
	}
	if p.hasWebSearchRequests {
		usage.WebSearchRequests = p.webSearchRequests
	}
	if p.inferenceGeo != "" {
		usage.InferenceGeo = p.inferenceGeo
	}
}

// claudeModelVersionPattern extracts the generation of a Claude model ID in the
// current naming scheme (claude-<family>-<major>[-<minor>]); a trailing 8-digit
// date is not a minor version.
var claudeModelVersionPattern = regexp.MustCompile(`claude-(opus|sonnet|haiku|fable|mythos)-(\d+)(?:[-.](\d{1,2}))?(?:$|[^0-9])`)

// claudeModelSupportsInferenceGeo reports whether model is Claude 4.6 or later,
// the models on which inference_geo "us" carries the 1.1x price.
func claudeModelSupportsInferenceGeo(model string) bool {
	id := strings.ToLower(strings.TrimSpace(model))
	if !strings.Contains(id, "claude") {
		return false
	}
	// Fable and Mythos (including Mythos Preview) all post-date Claude 4.6.
	if strings.Contains(id, "claude-fable") || strings.Contains(id, "claude-mythos") {
		return true
	}
	m := claudeModelVersionPattern.FindStringSubmatch(id)
	if m == nil {
		return false
	}
	major, _ := strconv.Atoi(m[2])
	minor := 0
	if m[3] != "" {
		minor, _ = strconv.Atoi(m[3])
	}
	return major > 4 || (major == 4 && minor >= 6)
}

// claudeInferenceGeoPriceFactor returns 1.1 when the upstream reported US-only
// inference for a model that prices it, otherwise 1.
func claudeInferenceGeoPriceFactor(usage ClaudeUsage, model string) float64 {
	if strings.EqualFold(usage.InferenceGeo, "us") && claudeModelSupportsInferenceGeo(model) {
		return claudeUSInferencePriceFactor
	}
	return 1
}

// claudeWebSearchBillable reports whether usage carries Claude server-side web
// searches to bill at the official per-search price.
func claudeWebSearchBillable(usage ClaudeUsage, billingModel string) bool {
	return usage.WebSearchRequests > 0 && strings.Contains(strings.ToLower(billingModel), "claude")
}

// claudeWebSearchFee is the official web search fee (before rate multipliers)
// for usage, or 0 when nothing is billable.
func claudeWebSearchFee(usage ClaudeUsage, billingModel string) float64 {
	if !claudeWebSearchBillable(usage, billingModel) {
		return 0
	}
	return claudeWebSearchPricePerRequest * float64(usage.WebSearchRequests)
}
