//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestHaiku55_PromptOver100kPaysOfficialTierWithGroupSwitchOff(t *testing.T) {
	// Prompt = 15k input + 100k cache read = 115k > 100k -> every category x5:
	// 15000 x $0.50/MTok + 100000 x $0.05/MTok + 1000 x $2.50/MTok
	// = 0.0075 + 0.005 + 0.0025 = 0.015.
	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "haiku55_over_100k",
		Model:     "claude-haiku-5-5",
		Usage:     ClaudeUsage{InputTokens: 15000, CacheReadInputTokens: 100000, OutputTokens: 1000},
	}, anthropicAccountForTest(), false)
	require.InDelta(t, 0.0075, log.InputCost, 1e-12)
	require.InDelta(t, 0.005, log.CacheReadCost, 1e-12)
	require.InDelta(t, 0.0025, log.OutputCost, 1e-12)
	require.InDelta(t, 0.015, log.TotalCost, 1e-12)
	require.True(t, log.LongContextBillingApplied)
}

func TestHaiku55_PromptOfExactly100kStaysOnBaseTier(t *testing.T) {
	// Strictly greater: 100k is still base: 100000 x $0.10/MTok + 1000 x $0.50/MTok = 0.0105.
	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "haiku55_at_100k",
		Model:     "claude-haiku-5-5",
		Usage:     ClaudeUsage{InputTokens: 100000, OutputTokens: 1000},
	}, anthropicAccountForTest(), false)
	require.InDelta(t, 0.0105, log.TotalCost, 1e-12)
	require.False(t, log.LongContextBillingApplied)
}

func TestLongContextSwitch_StillGatesOptionalLadders(t *testing.T) {
	billing := NewBillingService(&config.Config{}, newStubPricingServiceFromJSON(t, `{
		"claude-sonnet-4-5": {"input_cost_per_token": 3e-6, "output_cost_per_token": 1.5e-5,
			"input_cost_per_token_above_200k_tokens": 6e-6, "output_cost_per_token_above_200k_tokens": 2.25e-5,
			"litellm_provider": "anthropic"}
	}`))
	resolver := NewModelPricingResolver(nil, billing)
	tokens := UsageTokens{InputTokens: 300000, OutputTokens: 1000}
	for _, tc := range []struct {
		enabled bool
		want    float64
	}{
		{enabled: false, want: 300000*3e-6 + 1000*1.5e-5},
		{enabled: true, want: 300000*6e-6 + 1000*2.25e-5},
	} {
		group := &Group{ID: 3, RateMultiplier: 1, LongContextPricingEnabled: tc.enabled}
		cost, err := billing.CalculateTokenCostForRequest(TokenCostRequest{
			Ctx: context.Background(), Model: "claude-sonnet-4-5", Group: group, Tokens: tokens,
			RateMultiplier: 1, Resolver: resolver,
		})
		require.NoError(t, err)
		require.InDelta(t, tc.want, cost.TotalCost, 1e-12, "switch=%v", tc.enabled)
	}
}

func TestClaudeInferenceGeo_AllCategoriesAndNotTheSearchFee(t *testing.T) {
	// Haiku 5.5 over 100k with US inference: tier x5 and geo x1.1 stack.
	// (0.0075 + 0.005 + 0.0025) x 1.1 = 0.0165, plus 2 searches at $0.01 (no geo premium) = 0.0365.
	log := recordClaudeUsageForTest(t, 1.0, false, &ForwardResult{
		RequestID: "geo_haiku_tier",
		Model:     "claude-haiku-5-5",
		Usage: ClaudeUsage{InputTokens: 15000, CacheReadInputTokens: 100000, OutputTokens: 1000,
			InferenceGeo: "us", WebSearchRequests: 2},
	}, anthropicAccountForTest(), false)
	require.InDelta(t, 0.0075*1.1, log.InputCost, 1e-12)
	require.InDelta(t, 0.005*1.1, log.CacheReadCost, 1e-12)
	require.InDelta(t, 0.0025*1.1, log.OutputCost, 1e-12)
	require.InDelta(t, 0.0365, log.TotalCost, 1e-12)
}
