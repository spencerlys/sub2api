package service

import (
	"net/http"
	"strings"

	"github.com/tidwall/gjson"
)

// isAnthropicFeatureCreditsRequired reports Anthropic's 429 for a paid add-on
// (fast mode, for example) that the organization has no usage credits for.
//
// The status is 429, but the account's included allowance is untouched: the
// same account keeps serving every request that does not ask for the add-on.
// Treating it as an account rate limit benches a healthy account until the
// credit reset (the start of next month), and failing over only repeats the
// same rejection on the next account.
//
// Structured form: error.details.error_code=credits_required with
// exhausted_included_allowance=false. When the allowance really is exhausted
// (true), or the flag is missing, the response is not treated as an add-on
// rejection. Some responses carry no details at all; for those only the exact
// fast-mode wording counts.
func isAnthropicFeatureCreditsRequired(statusCode int, body []byte) bool {
	if statusCode != http.StatusTooManyRequests || len(body) == 0 {
		return false
	}
	details := gjson.GetBytes(body, "error.details")
	if details.Exists() {
		if !strings.EqualFold(strings.TrimSpace(details.Get("error_code").String()), "credits_required") {
			return false
		}
		exhausted := details.Get("exhausted_included_allowance")
		return exhausted.Exists() && exhausted.Type == gjson.False
	}
	msg := strings.ToLower(strings.TrimSpace(gjson.GetBytes(body, "error.message").String()))
	return strings.Contains(msg, "usage credits are required for fast mode")
}
