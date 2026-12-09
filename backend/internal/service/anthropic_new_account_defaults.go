package service

// New Anthropic OAuth / setup-token accounts start on the smallest plan's limits:
// the built-in "pro" tier preset. Nobody knows an account's plan until it has served
// traffic, and a larger plan's limits let a Pro account run past its 5-hour
// allowance, because the window cap is only checked when a request picks the
// account and the requests already in flight carry it over 100%.
//
// The admin create dialog applies the same preset itself; these values cover the
// paths that skip it (batch create, data import, CRS sync, API calls that leave the
// fields out). Explicit values from the caller always win.
//
// They mirror PRO in frontend/src/constants/accountTierPresets.ts;
// TestNewAnthropicSubscriptionDefaultsMirrorFrontendProPreset fails if the two drift.
const (
	newAnthropicSubscriptionPriority           = 2
	newAnthropicSubscriptionConcurrency        = 2
	newAnthropicSubscriptionLoadFactor         = 3
	newAnthropicSubscriptionMaxSessions        = 2
	newAnthropicSubscriptionSessionIdleMinutes = 10
	newAnthropicSubscriptionBaseRPM            = 25
	newAnthropicSubscriptionRPMStickyBuffer    = 5
	// USD at official list price spent in the current 5-hour window.
	newAnthropicSubscriptionWindowCostLimit   = 10
	newAnthropicSubscriptionWindowCostReserve = 3
)

func isAnthropicSubscriptionAccount(platform, accountType string) bool {
	return platform == PlatformAnthropic && (accountType == AccountTypeOAuth || accountType == AccountTypeSetupToken)
}
