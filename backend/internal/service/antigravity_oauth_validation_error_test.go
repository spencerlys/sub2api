package service

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

// Google's answer to a refresh token it does not accept, as the Antigravity
// client reports it (2026-12-10, admin "add account by refresh token" form).
const antigravityInvalidGrantText = `token 刷新失败 (HTTP 400): { "error": "invalid_grant", "error_description": "Bad Request" }`

func TestAntigravityRefreshTokenValidationError_RejectedTokenIsANamed400(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"invalid_grant", "invalid_client", "unauthorized_client", "access_denied"} {
		cause := fmt.Errorf(`token 刷新失败 (HTTP 400): { "error": "%s" }`, code)
		err := antigravityRefreshTokenValidationError(cause)

		status, body := infraerrors.ToHTTP(err)
		require.Equal(t, http.StatusBadRequest, status, code)
		require.Equal(t, antigravityRefreshTokenRejectedReason, body.Reason, code)
		require.Equal(t, map[string]string{"error": code}, body.Metadata, code)
		require.ErrorIs(t, err, cause, "the upstream text stays attached for the log")
	}
}

func TestAntigravityRefreshTokenValidationError_UnreachableGoogleIsANamed503(t *testing.T) {
	t.Parallel()

	dial := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	// RefreshToken wraps connection failures like this before returning them.
	err := antigravityRefreshTokenValidationError(fmt.Errorf("proxy unavailable: %w", dial))

	status, body := infraerrors.ToHTTP(err)
	require.Equal(t, http.StatusServiceUnavailable, status)
	require.Equal(t, antigravityOAuthUnreachableReason, body.Reason)
}

func TestAntigravityRefreshTokenValidationError_OtherFailuresAreUnchanged(t *testing.T) {
	t.Parallel()

	cause := errors.New("token 刷新失败 (重试后): token 刷新失败 (HTTP 500): backend error")
	require.Same(t, cause, antigravityRefreshTokenValidationError(cause))
}

// The background refresh service decides "do not retry" from the same codes; the
// refactor that exposed the code must not change that answer.
func TestIsNonRetryableAntigravityOAuthError(t *testing.T) {
	t.Parallel()

	require.True(t, isNonRetryableAntigravityOAuthError(errors.New(antigravityInvalidGrantText)))
	require.False(t, isNonRetryableAntigravityOAuthError(errors.New("token 刷新失败 (HTTP 500): backend error")))
	require.Equal(t, "invalid_grant", antigravityOAuthRejectionCode(errors.New(antigravityInvalidGrantText)))
	require.Empty(t, antigravityOAuthRejectionCode(nil))
}
