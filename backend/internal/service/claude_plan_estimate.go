package service

import (
	"math"
	"time"
)

// Claude OAuth and setup-token accounts never report their subscription plan to
// the gateway, and asking Anthropic for it would be an extra upstream request.
// The gateway already sees two numbers for every such account:
//
//   - session_window_utilization: the share of the current 5-hour window that
//     Anthropic says is used (anthropic-ratelimit-unified-5h-utilization), and
//   - usage_logs.total_cost: the list-price USD the gateway served through it.
//
// Cost served in a window ÷ the window's utilisation estimates the list-price
// size of a full window, which differs by plan. The result is display-only:
// scheduling, limits and tier presets never read it.

const (
	// ClaudePlanEstimateExtraKey holds the persisted estimate on Account.Extra.
	// Only ClaudePlanEstimateService writes it; account edits keep the stored value.
	ClaudePlanEstimateExtraKey = "claude_plan_estimate"
	// PassiveUsage5hSampledAtExtraKey dates session_window_utilization. The shared
	// passive_usage_sampled_at also moves on weekly-only samples (for example a 429
	// without 5h headers), so it cannot tell when the 5h reading was taken.
	PassiveUsage5hSampledAtExtraKey = "passive_usage_5h_sampled_at"

	ClaudePlanPro    = "pro"
	ClaudePlanMax5x  = "max_5x"
	ClaudePlanMax20x = "max_20x"
)

// claudePlanFullWindowUSD is the list-price USD one full 5-hour window holds,
// calibrated on this gateway's live traffic. Classification picks the nearest
// value on a log scale, so the boundaries sit at the geometric means:
// about $60 (Pro | Max 5x) and about $272 (Max 5x | Max 20x).
var claudePlanFullWindowUSD = [...]struct {
	plan string
	usd  float64
}{
	{ClaudePlanPro, 27},
	{ClaudePlanMax5x, 135},
	{ClaudePlanMax20x, 550},
}

const (
	// A reading error of one percentage point moves a 10% sample by 10%, well
	// inside the 2x gap between a plan's centre and its boundary. Below 10% the
	// rounding of the header starts to dominate.
	claudePlanEstimateMinUtilization = 0.10
	// The header is a fraction of the window; a value far above 1 is malformed.
	claudePlanEstimateMaxUtilization = 1.2
	// One large request costs a dollar or two and can be in flight (counted by
	// Anthropic, not yet logged) when utilisation is read. Five dollars keeps that
	// skew near 20%, still inside the 2x margin. A Pro window qualifies from about
	// 19% utilisation, a Max window from 10%.
	claudePlanEstimateMinWindowCostUSD = 5.0
	// A stored estimate this old gives way to any qualifying newer sample, so a
	// plan change shows up within a week even if the new plan serves less cost.
	claudePlanEstimateRefreshAfter = 7 * 24 * time.Hour

	claudeSessionWindowLength = 5 * time.Hour
)

// ClaudePlanEstimate is the evidence behind an estimated Claude plan.
type ClaudePlanEstimate struct {
	// Plan is ClaudePlanPro, ClaudePlanMax5x or ClaudePlanMax20x.
	Plan string `json:"plan"`
	// FullWindowUSD is WindowCostUSD / Utilization: the implied size of a full window.
	FullWindowUSD float64 `json:"full_window_usd"`
	// WindowCostUSD is the list-price cost the gateway served from WindowStart to MeasuredAt.
	WindowCostUSD float64 `json:"window_cost_usd"`
	// Utilization is Anthropic's 0-1 reading of the window at MeasuredAt.
	Utilization float64   `json:"utilization"`
	WindowStart time.Time `json:"window_start"`
	MeasuredAt  time.Time `json:"measured_at"`
}

// ClaudePlanSample is one utilisation reading and the cost served up to it.
type ClaudePlanSample struct {
	WindowCostUSD float64
	Utilization   float64
	WindowStart   time.Time
	MeasuredAt    time.Time
}

// ClassifyClaudePlan returns the plan whose full-window size is nearest on a log
// scale, or "" for a non-positive or non-finite size.
func ClassifyClaudePlan(fullWindowUSD float64) string {
	if !(fullWindowUSD > 0) || math.IsInf(fullWindowUSD, 0) {
		return ""
	}
	best, bestDistance := "", math.Inf(1)
	for _, tier := range claudePlanFullWindowUSD {
		if distance := math.Abs(math.Log(fullWindowUSD / tier.usd)); distance < bestDistance {
			best, bestDistance = tier.plan, distance
		}
	}
	return best
}

// EstimateClaudePlan turns a sample into an estimate, or reports false when the
// sample is too thin to trust; showing nothing beats showing a guess.
func EstimateClaudePlan(sample ClaudePlanSample) (*ClaudePlanEstimate, bool) {
	if sample.Utilization < claudePlanEstimateMinUtilization || sample.Utilization > claudePlanEstimateMaxUtilization {
		return nil, false
	}
	if sample.WindowCostUSD < claudePlanEstimateMinWindowCostUSD || math.IsInf(sample.WindowCostUSD, 0) {
		return nil, false
	}
	if sample.MeasuredAt.IsZero() || sample.WindowStart.IsZero() {
		return nil, false
	}
	full := sample.WindowCostUSD / sample.Utilization
	plan := ClassifyClaudePlan(full)
	if plan == "" {
		return nil, false
	}
	return &ClaudePlanEstimate{
		Plan:          plan,
		FullWindowUSD: roundTo(full, 2),
		WindowCostUSD: roundTo(sample.WindowCostUSD, 2),
		Utilization:   roundTo(sample.Utilization, 4),
		WindowStart:   sample.WindowStart.UTC(),
		MeasuredAt:    sample.MeasuredAt.UTC(),
	}, true
}

// ShouldReplaceClaudePlanEstimate keeps the best-evidenced estimate. Evidence is
// the cost the gateway itself served: the more of a window the gateway carried,
// the less outside use can drag the reading down. A later reading of the same
// window always carries at least as much cost, so the stored estimate follows a
// window to its end and then survives the reset. A newer sample with less
// evidence replaces it only once the stored one is older than a week.
func ShouldReplaceClaudePlanEstimate(stored, candidate *ClaudePlanEstimate, now time.Time) bool {
	if candidate == nil {
		return false
	}
	if stored == nil {
		return true
	}
	if !candidate.MeasuredAt.After(stored.MeasuredAt) {
		return false
	}
	if candidate.WindowCostUSD > stored.WindowCostUSD {
		return true
	}
	return now.Sub(stored.MeasuredAt) >= claudePlanEstimateRefreshAfter
}

// ClaudePlanEstimateFromExtra reads a stored estimate; nil if absent or malformed.
func ClaudePlanEstimateFromExtra(extra map[string]any) *ClaudePlanEstimate {
	raw, ok := extra[ClaudePlanEstimateExtraKey].(map[string]any)
	if !ok {
		return nil
	}
	estimate := &ClaudePlanEstimate{
		FullWindowUSD: parseExtraFloat64(raw["full_window_usd"]),
		WindowCostUSD: parseExtraFloat64(raw["window_cost_usd"]),
		Utilization:   parseExtraFloat64(raw["utilization"]),
		WindowStart:   parseExtraTime(raw["window_start"]),
		MeasuredAt:    parseExtraTime(raw["measured_at"]),
	}
	estimate.Plan, _ = raw["plan"].(string)
	if !isClaudePlan(estimate.Plan) || estimate.MeasuredAt.IsZero() || estimate.WindowStart.IsZero() ||
		!(estimate.FullWindowUSD > 0) || !(estimate.WindowCostUSD > 0) || !(estimate.Utilization > 0) {
		return nil
	}
	return estimate
}

// ExtraValue is the JSON shape stored under ClaudePlanEstimateExtraKey.
func (e *ClaudePlanEstimate) ExtraValue() map[string]any {
	return map[string]any{
		"plan":            e.Plan,
		"full_window_usd": e.FullWindowUSD,
		"window_cost_usd": e.WindowCostUSD,
		"utilization":     e.Utilization,
		"window_start":    e.WindowStart.UTC().Format(time.RFC3339),
		"measured_at":     e.MeasuredAt.UTC().Format(time.RFC3339),
	}
}

// claudePlanReadingFromAccount returns the account's latest 5h utilisation
// reading and the window it belongs to. The window is [end-5h, end], the same
// definition UpdateSessionWindow uses; a reading outside it is stale.
func claudePlanReadingFromAccount(account *Account) (ClaudePlanSample, bool) {
	if account == nil || !account.IsAnthropicOAuthOrSetupToken() || account.SessionWindowEnd == nil {
		return ClaudePlanSample{}, false
	}
	utilization := parseExtraFloat64(account.Extra["session_window_utilization"])
	end := *account.SessionWindowEnd
	start := end.Add(-claudeSessionWindowLength)
	measuredAt := parseExtraTime(account.Extra[PassiveUsage5hSampledAtExtraKey])
	if measuredAt.IsZero() {
		// A reading taken before the 5h timestamp existed carries only the shared
		// one, which may be later than the reading. Counting cost up to it (at most
		// to the window's end) can only add cost, so such a reading never
		// understates the plan; the next dated reading with more cost replaces it.
		measuredAt = parseExtraTime(account.Extra["passive_usage_sampled_at"])
		if measuredAt.After(end) {
			measuredAt = end
		}
	}
	if utilization < claudePlanEstimateMinUtilization || measuredAt.IsZero() {
		return ClaudePlanSample{}, false
	}
	if measuredAt.Before(start) || measuredAt.After(end) {
		return ClaudePlanSample{}, false
	}
	return ClaudePlanSample{Utilization: utilization, WindowStart: start, MeasuredAt: measuredAt}, true
}

// keepStoredClaudePlanEstimate drops any client-supplied estimate from next and
// carries over the stored one, so account edits can neither forge nor lose it.
func keepStoredClaudePlanEstimate(next, stored map[string]any) {
	if next == nil {
		return
	}
	delete(next, ClaudePlanEstimateExtraKey)
	if value, ok := stored[ClaudePlanEstimateExtraKey]; ok {
		next[ClaudePlanEstimateExtraKey] = value
	}
}

func isClaudePlan(plan string) bool {
	for _, tier := range claudePlanFullWindowUSD {
		if tier.plan == plan {
			return true
		}
	}
	return false
}
