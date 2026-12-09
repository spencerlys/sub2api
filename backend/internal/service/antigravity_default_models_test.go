package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

// The models the Antigravity app offered on 2026-12-10 (Neon and Hydrogen with
// four effort levels, Carbon with three).
var antigravityAppMenuModels = []string{
	"gemini-4-neon-low", "gemini-4-neon-medium", "gemini-4-neon-high", "gemini-4-neon-xhigh",
	"gemini-4-carbon-low", "gemini-4-carbon-medium", "gemini-4-carbon-high",
	"gemini-4-hydrogen-low", "gemini-4-hydrogen-medium", "gemini-4-hydrogen-high", "gemini-4-hydrogen-xhigh",
}

var antigravityOffMenuGemini4Models = []string{
	"gemini-4-neon", "gemini-4-carbon", "gemini-4-hydrogen", "gemini-4-argon", "gemini-4-argon-high",
	"gemini-4-argon-medium", "gemini-4-argon-low", "gemini-4-hydrogen-sonar",
	"gemini-4-hydrogen-tiered-high", "gemini-4-hydrogen-tiered-xhigh",
}

// Like the allowlist these install process-wide state, so none of them is parallel.
func withAntigravityDefaultModels(t *testing.T, entries ...string) {
	t.Helper()
	SetAntigravityDefaultModels(entries)
	t.Cleanup(func() { SetAntigravityDefaultModels(nil) })
}

func antigravityExplicitList(models ...string) map[string]any {
	list := make(map[string]any, len(models))
	for _, model := range models {
		list[model] = model
	}
	return list
}

func TestAntigravityDefaultModels_OffByDefault(t *testing.T) {
	require.False(t, antigravityDefaultModelsConfigured())
	require.False(t, AntigravityModelListRestricted())
	require.Equal(t, domain.DefaultAntigravityModelMapping, antigravityDefaultModelMapping())

	// Upstream behaviour: an explicit list is topped up at runtime.
	account := antigravityAccountWithMapping(antigravityExplicitList("gemini-4-carbon-high"))
	require.True(t, account.IsModelSupported("gemini-4-neon-xhigh"))
}

func TestSetAntigravityDefaultModels_ParsesEntries(t *testing.T) {
	t.Cleanup(func() { SetAntigravityDefaultModels(nil) })

	require.Equal(t, []string{"gemini-4-neon-low", "gemini-4-carbon-high"},
		SetAntigravityDefaultModels([]string{" gemini-4-neon-low , gemini-4-carbon-high ", "", "gemini-4-neon-low"}))
	require.True(t, antigravityDefaultModelsConfigured())
	require.True(t, AntigravityModelListRestricted())

	require.Nil(t, SetAntigravityDefaultModels([]string{" , "}))
	require.False(t, antigravityDefaultModelsConfigured())
}

func TestAntigravityDefaultModels_AccountWithoutItsOwnListServesOnlyThem(t *testing.T) {
	withAntigravityDefaultModels(t, antigravityAppMenuModels...)
	catalogueSize := len(domain.DefaultAntigravityModelMapping)
	account := antigravityAccountWithMapping(nil)

	require.Len(t, account.GetModelMapping(), len(antigravityAppMenuModels))
	for _, model := range antigravityAppMenuModels {
		require.True(t, account.IsModelSupported(model), model)
		require.Equal(t, model, mapAntigravityModel(account, model), model)
	}
	for _, model := range append(append([]string{}, antigravityOffMenuGemini4Models...), notGemini4Models...) {
		require.False(t, account.IsModelSupported(model), model)
		require.Empty(t, mapAntigravityModel(account, model), model)
	}
	require.Len(t, domain.DefaultAntigravityModelMapping, catalogueSize, "the built-in catalogue must not be modified")
}

// The stored list is the truth: nothing is added at runtime, so a model taken
// off one account (say XHigh on a smaller plan) stays off.
func TestAntigravityDefaultModels_ExplicitListIsServedAsSaved(t *testing.T) {
	withAntigravityDefaultModels(t, antigravityAppMenuModels...)
	account := antigravityAccountWithMapping(antigravityExplicitList("gemini-4-carbon-medium", "gemini-4-neon-high"))

	require.Len(t, account.GetModelMapping(), 2)
	require.True(t, account.IsModelSupported("gemini-4-carbon-medium"))
	require.True(t, account.IsModelSupported("gemini-4-neon-high"))
	for _, model := range []string{"gemini-4-neon-xhigh", "gemini-4-hydrogen-low", "gemini-4-carbon", "gemini-3.8-flash"} {
		require.False(t, account.IsModelSupported(model), model)
		require.Empty(t, mapAntigravityModel(account, model), model)
	}
}

// Models outside the defaults are not gone: adding one to an account turns it on
// for that account only.
func TestAntigravityDefaultModels_OtherModelsWorkOnceAddedToAnAccount(t *testing.T) {
	withAntigravityDefaultModels(t, antigravityAppMenuModels...)
	list := antigravityExplicitList(antigravityAppMenuModels...)
	list["gemini-4-argon"] = "gemini-4-argon-high"
	list["gemini-4-hydrogen-sonar"] = "gemini-4-hydrogen-sonar"
	withExtra := antigravityAccountWithMapping(list)
	plain := antigravityAccountWithMapping(antigravityExplicitList(antigravityAppMenuModels...))

	require.Equal(t, "gemini-4-argon-high", mapAntigravityModel(withExtra, "gemini-4-argon"))
	require.Equal(t, "gemini-4-hydrogen-sonar", mapAntigravityModel(withExtra, "gemini-4-hydrogen-sonar"))
	require.Empty(t, mapAntigravityModel(plain, "gemini-4-argon"))
	require.Empty(t, mapAntigravityModel(plain, "gemini-4-hydrogen-sonar"))
}

func TestAntigravityDefaultModels_AllowlistStillBoundsThem(t *testing.T) {
	withAntigravityModelAllowlist(t, "gemini-4-")
	withAntigravityDefaultModels(t, "gemini-4-carbon-high", "claude-opus-5-5-high")

	require.Equal(t, map[string]string{"gemini-4-carbon-high": "gemini-4-carbon-high"}, AntigravityDefaultModelCatalogue())

	account := antigravityAccountWithMapping(nil)
	require.True(t, account.IsModelSupported("gemini-4-carbon-high"))
	require.False(t, account.IsModelSupported("claude-opus-5-5-high"))

	// A Claude model added to an account by hand is still refused by the allowlist.
	added := antigravityAccountWithMapping(antigravityExplicitList("gemini-4-carbon-high", "claude-opus-5-5-high"))
	require.False(t, added.IsModelSupported("claude-opus-5-5-high"))
	require.Empty(t, mapAntigravityModel(added, "claude-opus-5-5-high"))
}

func TestAntigravityDefaultModels_CatalogueAliasAndUnknownName(t *testing.T) {
	withAntigravityDefaultModels(t, "gemini-4-argon", "gemini-5-future")
	account := antigravityAccountWithMapping(nil)

	// A known short name keeps its catalogue target; an unknown name is sent as is.
	require.Equal(t, "gemini-4-argon-high", mapAntigravityModel(account, "gemini-4-argon"))
	require.Equal(t, "gemini-5-future", mapAntigravityModel(account, "gemini-5-future"))
}

func TestAntigravityDefaultModelCatalogue_IsTheConfiguredDefaults(t *testing.T) {
	withAntigravityDefaultModels(t, antigravityAppMenuModels...)

	catalogue := AntigravityDefaultModelCatalogue()
	require.Len(t, catalogue, len(antigravityAppMenuModels))
	for _, model := range antigravityAppMenuModels {
		require.Equal(t, model, catalogue[model], model)
	}
}
