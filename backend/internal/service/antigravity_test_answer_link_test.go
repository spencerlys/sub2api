package service

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Google's answer to the admin test on an account it wants verified
// (2026-12-10), with the link it sends along.
const antigravityValidationRequiredBody = `{
  "error": {
    "code": 403,
    "message": "Verify your account to continue.",
    "status": "PERMISSION_DENIED",
    "details": [
      {
        "@type": "type.googleapis.com/google.rpc.ErrorInfo",
        "reason": "VALIDATION_REQUIRED",
        "domain": "cloudcode-pa.googleapis.com",
        "metadata": {"validation_url": "https://accounts.google.com/signin/continue?sarp=1&plt=example"}
      }
    ]
  }
}`

func TestAntigravityTestUpstreamAnswer_IncludesTheVerificationLink(t *testing.T) {
	t.Parallel()

	answer := antigravityTestUpstreamAnswer(http.StatusForbidden, []byte(antigravityValidationRequiredBody))

	require.Contains(t, answer, "403 Forbidden")
	require.Contains(t, answer, "VALIDATION_REQUIRED")
	require.Contains(t, answer, "Verify your account to continue.")
	require.Contains(t, answer, "https://accounts.google.com/signin/continue?sarp=1&plt=example")
}

func TestAntigravityTestUpstreamAnswer_NoLinkWhenGoogleSendsNone(t *testing.T) {
	t.Parallel()

	forbidden := antigravityTestUpstreamAnswer(http.StatusForbidden, []byte(`{"error":{"code":403,"message":"Permission denied on resource project x.","status":"PERMISSION_DENIED"}}`))
	require.NotContains(t, forbidden, "链接")

	// A link in a non-403 answer is not a verification link.
	exhausted := antigravityTestUpstreamAnswer(http.StatusTooManyRequests, []byte(`{"error":{"code":429,"message":"Resource has been exhausted. See https://example.com/verify","status":"RESOURCE_EXHAUSTED"}}`))
	require.NotContains(t, exhausted, "链接")
}
