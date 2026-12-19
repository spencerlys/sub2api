package claude

// Per-model request rules the Messages API enforces with a 400
// invalid_request_error. Model IDs are normalized like the effort catalog
// (provider prefixes, dated suffixes and dotted minors are folded).

func modelSet(ids ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}

// samplingRemovedModels reject non-default sampling parameters
// ("`temperature` is deprecated for this model."). Sonnet 5.5, Haiku 5.5 and
// the 5.2 models have their own, stricter rules elsewhere.
var samplingRemovedModels = modelSet(
	"claude-fable-5", "claude-fable-5-1",
	"claude-mythos-5", "claude-mythos-5-1",
	"claude-opus-5-5", "claude-opus-5",
	"claude-opus-4-8", "claude-opus-4-7",
	"claude-sonnet-5",
)

// prefillRemovedModels reject a conversation that ends with an assistant turn.
var prefillRemovedModels = modelSet(
	"claude-fable-5", "claude-fable-5-1", "claude-fable-5-2",
	"claude-mythos-5", "claude-mythos-5-1", "claude-mythos-5-2",
	"claude-opus-5-5", "claude-opus-5",
	"claude-opus-4-8", "claude-opus-4-7", "claude-opus-4-6",
	"claude-sonnet-5-5", "claude-sonnet-5", "claude-sonnet-4-6",
	"claude-haiku-5-5",
)

// maxOutput128KModels cap max_tokens at 128000.
var maxOutput128KModels = prefillRemovedModels

// NormalizeModelIDForRules returns the canonical model ID used by the rules below.
func NormalizeModelIDForRules(model string) string {
	return normalizeEffortModelID(model)
}

// SamplingParamsRemoved reports whether the model rejects non-default
// temperature and any top_k.
func SamplingParamsRemoved(model string) bool {
	_, ok := samplingRemovedModels[normalizeEffortModelID(model)]
	return ok
}

// AssistantPrefillRemoved reports whether the model rejects a final assistant turn.
func AssistantPrefillRemoved(model string) bool {
	_, ok := prefillRemovedModels[normalizeEffortModelID(model)]
	return ok
}

// MaxOutputTokensLimit returns the output-token cap for models where it is
// known, or 0.
func MaxOutputTokensLimit(model string) int {
	if _, ok := maxOutput128KModels[normalizeEffortModelID(model)]; ok {
		return 128000
	}
	return 0
}
