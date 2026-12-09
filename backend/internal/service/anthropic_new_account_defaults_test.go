//go:build unit

package service

import (
	"errors"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// The backend's built-in values for new Anthropic OAuth / setup-token accounts must
// stay the frontend's built-in Pro preset, which the create dialog applies. When
// this fails, change both files together.
func TestNewAnthropicSubscriptionDefaultsMirrorFrontendProPreset(t *testing.T) {
	const path = "../../../frontend/src/constants/accountTierPresets.ts"
	src, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("frontend sources not available")
	}
	require.NoError(t, err)

	tier := regexp.MustCompile(`export const NEW_SUBSCRIPTION_ACCOUNT_TIER: AccountTierPresetId = '(\w+)'`).FindSubmatch(src)
	require.NotNil(t, tier, "NEW_SUBSCRIPTION_ACCOUNT_TIER not found in %s", path)
	require.Equal(t, "pro", string(tier[1]), "new accounts must start on the preset mirrored here")

	block := regexp.MustCompile(`(?s)const PRO: AccountTierPresetDefinition = \{.*?defaults: \{(.*?)\}`).FindSubmatch(src)
	require.NotNil(t, block, "PRO preset not found in %s", path)
	frontend := map[string]string{}
	for _, field := range regexp.MustCompile(`(\w+):\s*([\w.]+)`).FindAllSubmatch(block[1], -1) {
		frontend[string(field[1])] = string(field[2])
	}

	backend := map[string]string{
		"priority":                     strconv.Itoa(newAnthropicSubscriptionPriority),
		"concurrency":                  strconv.Itoa(newAnthropicSubscriptionConcurrency),
		"load_factor":                  strconv.Itoa(newAnthropicSubscriptionLoadFactor),
		"enable_tls_fingerprint":       "true", // applyOptimalAccountCreateDefaults turns it on when omitted
		"max_sessions":                 strconv.Itoa(newAnthropicSubscriptionMaxSessions),
		"session_idle_timeout_minutes": strconv.Itoa(newAnthropicSubscriptionSessionIdleMinutes),
		"base_rpm":                     strconv.Itoa(newAnthropicSubscriptionBaseRPM),
		"rpm_sticky_buffer":            strconv.Itoa(newAnthropicSubscriptionRPMStickyBuffer),
		"window_cost_limit":            strconv.Itoa(newAnthropicSubscriptionWindowCostLimit),
		"window_cost_sticky_reserve":   strconv.Itoa(newAnthropicSubscriptionWindowCostReserve),
	}
	require.Equal(t, backend, frontend,
		"backend/internal/service/anthropic_new_account_defaults.go and PRO in %s differ", path)
}

func TestApplyOptimalAccountCreateDefaultsFillsCRSClaudeAccountsFromProTier(t *testing.T) {
	// CRS sync sets concurrency 3 and the source priority itself and leaves the rest out.
	account := &Account{
		Platform:    PlatformAnthropic,
		Type:        AccountTypeOAuth,
		Concurrency: 3,
		Priority:    50,
		Extra:       map[string]any{"crs_account_id": "crs-1"},
	}
	applyOptimalAccountCreateDefaults(account, true)

	require.Equal(t, 3, account.Concurrency)
	require.Equal(t, 50, account.Priority)
	require.NotNil(t, account.LoadFactor)
	require.Equal(t, newAnthropicSubscriptionLoadFactor, *account.LoadFactor)
	require.Equal(t, newAnthropicSubscriptionMaxSessions, account.Extra["max_sessions"])
	require.Equal(t, newAnthropicSubscriptionBaseRPM, account.Extra["base_rpm"])
	require.Equal(t, newAnthropicSubscriptionWindowCostLimit, account.Extra["window_cost_limit"])
	require.Equal(t, newAnthropicSubscriptionWindowCostReserve, account.Extra["window_cost_sticky_reserve"])
}

func TestUpdateConcurrencyNormalizationUnchangedForAnthropicSubscriptions(t *testing.T) {
	// Only creation starts on the Pro tier; an update that clears concurrency on an
	// existing account keeps the old subscription fallback.
	require.Equal(t, 8, normalizeAccountConcurrency(PlatformAnthropic, AccountTypeOAuth, nil, 0))
	require.Equal(t, 8, normalizeAccountConcurrency(PlatformAnthropic, AccountTypeSetupToken, nil, 0))
	require.Equal(t, 5, normalizeAccountConcurrency(PlatformAnthropic, AccountTypeOAuth, nil, 5))
}
