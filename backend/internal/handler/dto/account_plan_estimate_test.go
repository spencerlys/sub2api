package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func claudePlanEstimateExtra() map[string]any {
	return map[string]any{
		"plan":            service.ClaudePlanMax5x,
		"full_window_usd": 131.2,
		"window_cost_usd": 45.92,
		"utilization":     0.35,
		"window_start":    "2026-12-01T10:00:00Z",
		"measured_at":     "2026-12-01T13:30:00Z",
	}
}

func decodeAccountJSON(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	out := map[string]any{}
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func TestAccountDTO_ExposesClaudePlanEstimateOnly(t *testing.T) {
	src := &service.Account{
		ID: 7, Name: "claude", Platform: service.PlatformAnthropic, Type: service.AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "at-secret", "refresh_token": "rt-secret"},
		Extra: map[string]any{
			service.ClaudePlanEstimateExtraKey: claudePlanEstimateExtra(),
			"session_window_utilization":       0.35,
		},
	}

	account := AccountFromService(src)
	require.NotNil(t, account.PlanEstimate)
	require.Equal(t, &service.ClaudePlanEstimate{
		Plan:          service.ClaudePlanMax5x,
		FullWindowUSD: 131.2,
		WindowCostUSD: 45.92,
		Utilization:   0.35,
		WindowStart:   time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		MeasuredAt:    time.Date(2026, 12, 1, 13, 30, 0, 0, time.UTC),
	}, account.PlanEstimate)
	// The raw key is lifted out of extra; the rest of extra is untouched.
	require.NotContains(t, account.Extra, service.ClaudePlanEstimateExtraKey)
	require.Equal(t, 0.35, account.Extra["session_window_utilization"])
	// Credentials stay redacted.
	require.NotContains(t, account.Credentials, "access_token")
	require.NotContains(t, account.Credentials, "refresh_token")

	full := decodeAccountJSON(t, account)
	require.Equal(t, map[string]any{
		"plan":            "max_5x",
		"full_window_usd": 131.2,
		"window_cost_usd": 45.92,
		"utilization":     0.35,
		"window_start":    "2026-12-01T10:00:00Z",
		"measured_at":     "2026-12-01T13:30:00Z",
	}, full["plan_estimate"])
	require.NotContains(t, full["credentials"], "access_token")

	// The compact list item used by the accounts page carries the same field.
	lite := decodeAccountJSON(t, AccountListItemFromAccount(account))
	require.Equal(t, full["plan_estimate"], lite["plan_estimate"])
	require.NotContains(t, lite["extra"], service.ClaudePlanEstimateExtraKey)
}

func TestAccountDTO_OmitsPlanEstimateWhenNotApplicable(t *testing.T) {
	for name, src := range map[string]*service.Account{
		"no estimate yet": {ID: 1, Platform: service.PlatformAnthropic, Type: service.AccountTypeSetupToken, Extra: map[string]any{}},
		"malformed":       {ID: 2, Platform: service.PlatformAnthropic, Type: service.AccountTypeOAuth, Extra: map[string]any{service.ClaudePlanEstimateExtraKey: "max_20x"}},
		"anthropic api key": {ID: 3, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
			Extra: map[string]any{service.ClaudePlanEstimateExtraKey: claudePlanEstimateExtra()}},
		"openai keeps its reported plan": {ID: 4, Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
			Credentials: map[string]any{"plan_type": "plus", "access_token": "at-secret"},
			Extra:       map[string]any{service.ClaudePlanEstimateExtraKey: claudePlanEstimateExtra()}},
	} {
		t.Run(name, func(t *testing.T) {
			account := AccountFromService(src)
			require.Nil(t, account.PlanEstimate)
			require.NotContains(t, decodeAccountJSON(t, account), "plan_estimate")
			require.NotContains(t, account.Extra, service.ClaudePlanEstimateExtraKey)
		})
	}

	// Reported plans (OpenAI, Antigravity) keep arriving through the redacted credentials.
	openai := AccountFromService(&service.Account{ID: 5, Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
		Credentials: map[string]any{"plan_type": "plus", "access_token": "at-secret", "refresh_token": "rt-secret", "id_token": "id-secret"}})
	require.Equal(t, map[string]any{"plan_type": "plus"}, openai.Credentials)
	antigravity := AccountFromService(&service.Account{ID: 6, Platform: service.PlatformAntigravity, Type: service.AccountTypeOAuth,
		Credentials: map[string]any{"plan_type": "Ultra", "access_token": "at-secret", "refresh_token": "rt-secret"}})
	require.Equal(t, map[string]any{"plan_type": "Ultra"}, antigravity.Credentials)
}
