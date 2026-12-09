package service

import (
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

// These tests install a process-wide allowlist, so none of them is parallel:
// parallel tests in the package only resume after the serial ones finished.
func withAntigravityModelAllowlist(t *testing.T, entries ...string) {
	t.Helper()
	SetAntigravityAllowedModelPrefixes(entries)
	t.Cleanup(func() { SetAntigravityAllowedModelPrefixes(nil) })
}

func antigravityAccountWithMapping(mapping map[string]any) *Account {
	credentials := map[string]any{}
	if mapping != nil {
		credentials["model_mapping"] = mapping
	}
	return &Account{ID: 1, Platform: PlatformAntigravity, Type: AccountTypeOAuth, Credentials: credentials}
}

var notGemini4Models = []string{
	"gemini-3-flash", "gemini-3.8-flash", "gemini-3.6-flash-low", "gemini-2.5-pro", "gemini-pro-agent",
	"gemini-3.1-pro", "gemini-3.1-flash-image", "claude-sonnet-4-6", "claude-opus-5-5", "claude-fable-5-2",
	"gpt-oss-120b-medium", "tab_flash_lite_preview",
}

func TestAntigravityModelAllowlist_OffByDefault(t *testing.T) {
	account := antigravityAccountWithMapping(nil)

	require.Equal(t, len(domain.DefaultAntigravityModelMapping), len(account.GetModelMapping()))
	require.True(t, account.IsModelSupported("claude-sonnet-4-6"))
	require.True(t, account.IsModelSupported("gemini-3-flash"))
}

func TestAntigravityModelAllowlist_Gemini4Only_AccountWithoutItsOwnList(t *testing.T) {
	withAntigravityModelAllowlist(t, "gemini-4-")
	defaultSize := len(domain.DefaultAntigravityModelMapping)
	account := antigravityAccountWithMapping(nil)

	mapping := account.GetModelMapping()
	require.NotEmpty(t, mapping)
	for requested, target := range mapping {
		require.True(t, strings.HasPrefix(requested, "gemini-4-"), requested)
		require.True(t, strings.HasPrefix(target, "gemini-4-"), target)
	}
	for _, model := range []string{"gemini-4-argon", "gemini-4-carbon", "gemini-4-neon-xhigh", "gemini-4-hydrogen-sonar"} {
		require.True(t, account.IsModelSupported(model), model)
		require.NotEmpty(t, mapAntigravityModel(account, model), model)
	}
	require.Equal(t, "gemini-4-argon-high", mapAntigravityModel(account, "gemini-4-argon"))
	for _, model := range notGemini4Models {
		require.False(t, account.IsModelSupported(model), model)
		require.Empty(t, mapAntigravityModel(account, model), model)
	}
	require.Len(t, domain.DefaultAntigravityModelMapping, defaultSize, "the shared default catalogue must not be modified")
	require.Contains(t, domain.DefaultAntigravityModelMapping, "claude-sonnet-4-6")
}

// An account that stores every default model, Claude included (what the admin
// console saves for a new account). The allowlist decides, not the list.
func TestAntigravityModelAllowlist_Gemini4Only_AccountWithFullExplicitList(t *testing.T) {
	withAntigravityModelAllowlist(t, "gemini-4-")
	explicit := make(map[string]any, len(domain.DefaultAntigravityModelMapping))
	for requested, target := range domain.DefaultAntigravityModelMapping {
		explicit[requested] = target
	}
	account := antigravityAccountWithMapping(explicit)

	require.True(t, account.IsModelSupported("gemini-4-hydrogen-high"))
	for _, model := range notGemini4Models {
		require.False(t, account.IsModelSupported(model), model)
		require.Empty(t, mapAntigravityModel(account, model), model)
	}
}

func TestAntigravityModelAllowlist_AliasToAModelOutsideTheListIsDropped(t *testing.T) {
	withAntigravityModelAllowlist(t, "gemini-4-")
	account := antigravityAccountWithMapping(map[string]any{
		"gemini-4-argon":  "claude-opus-5-5-high", // allowed name, target outside the list
		"gemini-4-carbon": "gemini-4-carbon",
	})

	require.False(t, account.IsModelSupported("gemini-4-argon"))
	require.Empty(t, mapAntigravityModel(account, "gemini-4-argon"))
	require.True(t, account.IsModelSupported("gemini-4-carbon"))
}

// Elsewhere an empty mapping means "serves everything". Under the allowlist an
// account with nothing left must serve nothing.
func TestAntigravityModelAllowlist_NothingLeftMeansNothingServed(t *testing.T) {
	withAntigravityModelAllowlist(t, "gemini-4-")
	account := antigravityAccountWithMapping(map[string]any{"*": "claude-sonnet-5-5-high"})

	require.Empty(t, account.GetModelMapping())
	for _, model := range append([]string{"gemini-4-carbon", "anything"}, notGemini4Models...) {
		require.False(t, account.IsModelSupported(model), model)
		require.Empty(t, mapAntigravityModel(account, model), model)
	}
}

func TestAntigravityModelAllowlist_OtherPlatformsAreUntouched(t *testing.T) {
	withAntigravityModelAllowlist(t, "gemini-4-")
	claude := &Account{Platform: PlatformAnthropic, Type: AccountTypeOAuth, Credentials: map[string]any{
		"model_mapping": map[string]any{"claude-sonnet-4-6": "claude-sonnet-4-6"},
	}}
	gemini := &Account{Platform: PlatformGemini, Type: AccountTypeAPIKey, Credentials: map[string]any{}}

	require.True(t, claude.IsModelSupported("claude-sonnet-4-6"))
	require.True(t, gemini.IsModelSupported("gemini-2.5-pro"))
}

func TestSetAntigravityAllowedModelPrefixes_ParsesCommaSeparatedEntries(t *testing.T) {
	t.Cleanup(func() { SetAntigravityAllowedModelPrefixes(nil) })

	require.Equal(t, []string{"gemini-4-", "claude-"}, SetAntigravityAllowedModelPrefixes([]string{" gemini-4- , claude- ", ""}))
	require.Nil(t, SetAntigravityAllowedModelPrefixes([]string{" , "}))
	require.Nil(t, antigravityModelAllowlist())
}

func TestAntigravityDefaultModelCatalogue_FollowsTheAllowlist(t *testing.T) {
	require.Equal(t, domain.DefaultAntigravityModelMapping, AntigravityDefaultModelCatalogue())

	withAntigravityModelAllowlist(t, "gemini-4-")
	catalogue := AntigravityDefaultModelCatalogue()
	require.NotEmpty(t, catalogue)
	require.Less(t, len(catalogue), len(domain.DefaultAntigravityModelMapping))
	for requested, target := range catalogue {
		require.True(t, strings.HasPrefix(requested, "gemini-4-"), requested)
		require.True(t, strings.HasPrefix(target, "gemini-4-"), target)
	}
}
