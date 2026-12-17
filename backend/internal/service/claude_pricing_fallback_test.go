package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestClaudeFamilyFallback_Deterministic(t *testing.T) {
	// A catalog without claude-sonnet-5 but with several sonnet-4 cards, one of
	// which carries a 200k surcharge. Map iteration used to pick any of them.
	catalog := `{
		"claude-sonnet-4-20250514": {"input_cost_per_token": 3e-6, "output_cost_per_token": 1.5e-5, "input_cost_per_token_above_200k_tokens": 6e-6, "output_cost_per_token_above_200k_tokens": 2.25e-5},
		"claude-sonnet-4-5": {"input_cost_per_token": 3e-6, "output_cost_per_token": 1.5e-5, "input_cost_per_token_above_200k_tokens": 6e-6, "output_cost_per_token_above_200k_tokens": 2.25e-5},
		"claude-sonnet-4-5-20250929": {"input_cost_per_token": 3e-6, "output_cost_per_token": 1.5e-5},
		"claude-sonnet-4-6": {"input_cost_per_token": 3.1e-6, "output_cost_per_token": 1.5e-5},
		"claude-sonnet-4-6-preview": {"input_cost_per_token": 3.2e-6, "output_cost_per_token": 1.5e-5}
	}`
	pricing := newStubPricingServiceFromJSON(t, catalog)

	for i := 0; i < 200; i++ {
		got := pricing.GetModelPricing("claude-sonnet-5")
		require.Same(t, claudeSonnet5FallbackPricing, got, "iteration %d", i)
	}
	// An unknown sonnet name is still a guess, but always the same guess: the
	// entry whose dated base name equals the family pattern.
	first := pricing.GetModelPricing("claude-sonnet-x")
	require.NotNil(t, first)
	require.Same(t, pricing.pricingData["claude-sonnet-4-20250514"], first)
	for i := 0; i < 200; i++ {
		require.Same(t, first, pricing.GetModelPricing("claude-sonnet-x"), "iteration %d", i)
	}
	// Same-base-name entries resolve deterministically too.
	base := pricing.GetModelPricing("claude-sonnet-4-5-20991231")
	for i := 0; i < 200; i++ {
		require.Same(t, base, pricing.GetModelPricing("claude-sonnet-4-5-20991231"), "iteration %d", i)
	}
	require.Same(t, pricing.pricingData["claude-sonnet-4-5"], base)
}

func TestClaudeBuiltinPrices_Sonnet5AndMythos(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "resources", "model-pricing", "model_prices_and_context_window.json"))
	require.NoError(t, err)
	embedded := string(raw)
	type card struct{ in, out, w5m, w1h, read float64 }
	want := map[string]card{
		"claude-sonnet-5":   {2e-6, 10e-6, 2.5e-6, 4e-6, 0.2e-6},
		"claude-mythos-5":   {10e-6, 50e-6, 12.5e-6, 20e-6, 1e-6},
		"claude-mythos-5-1": {10e-6, 50e-6, 12.5e-6, 20e-6, 0.25e-6},
		"claude-mythos-5-2": {8e-6, 40e-6, 10e-6, 16e-6, 0.2e-6},
	}
	for _, source := range []string{"no_catalog", "embedded_catalog", "catalog_without_entries"} {
		var catalog *PricingService
		switch source {
		case "embedded_catalog":
			catalog = newStubPricingServiceFromJSON(t, embedded)
		case "catalog_without_entries":
			catalog = newStubPricingServiceFromJSON(t, `{"claude-sonnet-4-5": {"input_cost_per_token": 3e-6, "output_cost_per_token": 1.5e-5, "input_cost_per_token_above_200k_tokens": 6e-6, "output_cost_per_token_above_200k_tokens": 2.25e-5}}`)
		}
		billing := NewBillingService(&config.Config{}, catalog)
		for model, c := range want {
			for _, name := range []string{model, model + "-20260901", "anthropic/" + model} {
				t.Run(source+"/"+name, func(t *testing.T) {
					p, err := billing.GetModelPricing(name)
					require.NoError(t, err)
					require.InDelta(t, c.in, p.InputPricePerToken, 1e-15)
					require.InDelta(t, c.out, p.OutputPricePerToken, 1e-15)
					require.InDelta(t, c.w5m, p.CacheCreation5mPrice, 1e-15)
					require.InDelta(t, c.w1h, p.CacheCreation1hPrice, 1e-15)
					require.InDelta(t, c.read, p.CacheReadPricePerToken, 1e-15)
					// No long-context premium: 300k input + 1k output at the flat rate.
					cost, err := billing.CalculateCost(name, UsageTokens{InputTokens: 300000, OutputTokens: 1000}, 1)
					require.NoError(t, err)
					require.InDelta(t, 300000*c.in+1000*c.out, cost.TotalCost, 1e-12)
				})
			}
		}
	}
}
