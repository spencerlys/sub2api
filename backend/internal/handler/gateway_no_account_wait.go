package handler

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// noAccountRetryInterval is how often account selection is re-run while a
// request waits out a transient "no available accounts".
const noAccountRetryInterval = 500 * time.Millisecond

// noAccountWaitBudget decides how long a request whose FIRST account selection
// found no available account may wait and re-run selection
// (gateway.scheduling.no_account_wait_timeout). Re-running selection is local
// scheduling work only and enforces every per-account limit, so waiting never
// sends anything upstream.
//
// It returns 0 (answer at once, as before) when waiting cannot help:
//   - the feature is off (budget <= 0) or the error is not ErrNoAvailableAccounts;
//   - the reason is configuration (channel pricing restriction, unknown
//     composite target platform);
//   - the group has no eligible account at all, or none configured for the model;
//   - every model-capable account is cooling down for longer than the budget.
func noAccountWaitBudget(ctx context.Context, budget time.Duration, err error, diag service.ModelAvailabilityDiagnoser, groupID *int64, model, platform string) time.Duration {
	if budget <= 0 || err == nil || !errors.Is(err, service.ErrNoAvailableAccounts) {
		return 0
	}
	msg := err.Error()
	if strings.Contains(msg, "channel pricing restriction") || strings.Contains(msg, "composite target platform unknown") {
		return 0
	}
	if diag != nil {
		result := diag.DiagnoseModelAvailabilityForPlatform(ctx, groupID, model, platform)
		if !result.HasAccountsInPool || !result.HasModelSupport {
			return 0
		}
		if result.RetryAfterSeconds > 0 && time.Duration(result.RetryAfterSeconds)*time.Second > budget {
			return 0
		}
	}
	return budget
}
