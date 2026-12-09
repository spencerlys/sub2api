package service

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

const (
	claudeForceTokenRefreshExtraKey       = "claude_force_token_refresh"
	claudeForceTokenRefreshReasonExtraKey = "claude_force_token_refresh_reason"
	claudeForceTokenRefreshAtExtraKey     = "claude_force_token_refresh_at"
	// claudeForceTokenRefreshedAtExtraKey records when a forced refresh last
	// succeeded, so a token revoked again right after it is not refreshed again.
	claudeForceTokenRefreshedAtExtraKey = "claude_force_token_refreshed_at"

	// claudeRevokedTokenHold keeps an account whose access token Anthropic
	// reported as revoked out of rotation while the forced refresh is pending.
	// The refresh service resolves it within one check interval; a successful
	// refresh clears the hold early and a rejected one marks the account error.
	claudeRevokedTokenHold = 24 * time.Hour
	// claudeRevokedAgainWindow: a token reported revoked again within this
	// window after a successful forced refresh marks the account error.
	claudeRevokedAgainWindow = 30 * time.Minute
)

// isAnthropicOAuthTokenRevokedBody reports whether a 401 body is Anthropic's
// revoked-token error, e.g.
// {"type":"error","error":{"type":"authentication_error","message":"OAuth access token has been revoked."}}.
// Both the error type and the message phrase must match; an expired or
// otherwise invalid token keeps the ordinary 401 handling.
func isAnthropicOAuthTokenRevokedBody(body []byte) bool {
	if gjson.GetBytes(body, "error.type").String() != "authentication_error" {
		return false
	}
	msg := strings.ToLower(gjson.GetBytes(body, "error.message").String())
	return strings.Contains(msg, "oauth access token has been revoked")
}

func accountNeedsClaudeForceTokenRefresh(account *Account) bool {
	return account != nil &&
		account.Platform == PlatformAnthropic &&
		account.Type == AccountTypeOAuth &&
		account.getExtraBool(claudeForceTokenRefreshExtraKey)
}

func claudeForceTokenRefreshSucceededWithin(account *Account, now time.Time, window time.Duration) bool {
	if account == nil {
		return false
	}
	refreshedAt := account.getExtraTime(claudeForceTokenRefreshedAtExtraKey)
	if refreshedAt.IsZero() || refreshedAt.After(now) {
		return false
	}
	return now.Sub(refreshedAt) < window
}

func claudeForceTokenRefreshExtra(reason string, now time.Time) map[string]any {
	return map[string]any{
		claudeForceTokenRefreshExtraKey:       true,
		claudeForceTokenRefreshReasonExtraKey: reason,
		claudeForceTokenRefreshAtExtraKey:     now.UTC().Format(time.RFC3339),
	}
}

func clearClaudeForceTokenRefreshExtra() map[string]any {
	return map[string]any{
		claudeForceTokenRefreshExtraKey:       false,
		claudeForceTokenRefreshReasonExtraKey: "",
		claudeForceTokenRefreshAtExtraKey:     "",
	}
}

// handleAnthropicOAuthTokenRevoked handles Anthropic's 401 "OAuth access token
// has been revoked" for an OAuth account that has a refresh_token. A revoked
// token is not near expiry, so the refresh service would never replace it and
// the plain 401 cooldown would send it upstream again once it lapses. Instead:
//   - request one forced refresh, carried out by the refresh service through
//     the locked refresh path (ClaudeTokenRefresher.NeedsRefresh reads the
//     marker); credentials are never written from the request snapshot here;
//   - hold the account unschedulable until that refresh resolves: success
//     clears the hold, a permanent rejection marks the account error;
//   - a token reported revoked again shortly after a successful forced refresh
//     marks the account error instead of starting another refresh.
func (s *RateLimitService) handleAnthropicOAuthTokenRevoked(ctx context.Context, account *Account, upstreamMsg string) {
	// The scheduling snapshot does not carry these Extra keys; read them from
	// the database and fall back to the snapshot only if that fails.
	current := account
	if latest, err := s.accountRepo.GetByID(ctx, account.ID); err == nil && latest != nil {
		current = latest
	} else if err != nil {
		slog.Warn("claude_oauth_401_revoked_reload_failed", "account_id", account.ID, "error", err)
	}

	detail := upstreamMsg
	if detail == "" {
		detail = "OAuth access token has been revoked"
	}
	now := time.Now()
	pending := accountNeedsClaudeForceTokenRefresh(current)
	if !pending && claudeForceTokenRefreshSucceededWithin(current, now, claudeRevokedAgainWindow) {
		s.handleAuthError(ctx, account, "OAuth 401: token revoked again within 30m after a forced token refresh: "+detail)
		return
	}
	if !pending {
		updates := claudeForceTokenRefreshExtra("401_revoked", now)
		if err := s.accountRepo.UpdateExtra(ctx, account.ID, updates); err != nil {
			// Nothing would resolve a long hold without the marker; keep the
			// ordinary 401 cooldown so the next revoked answer retries the request.
			slog.Warn("claude_oauth_401_revoked_force_refresh_mark_failed", "account_id", account.ID, "error", err)
			s.setOAuth401Cooldown(ctx, account, "OAuth 401: "+detail)
			return
		}
		mergeAccountExtra(account, updates)
		slog.Info("claude_oauth_401_revoked_force_refresh_requested", "account_id", account.ID)
	}

	until := now.Add(claudeRevokedTokenHold)
	reason := "OAuth 401: " + detail + " (held until a forced token refresh succeeds)"
	s.notifyAccountSchedulingBlocked(account, until, "oauth_401_revoked")
	if err := s.accountRepo.SetTempUnschedulable(ctx, account.ID, until, reason); err != nil {
		slog.Warn("claude_oauth_401_revoked_hold_failed", "account_id", account.ID, "error", err)
	}
}

// clearClaudeForceTokenRefresh resolves a pending forced refresh. On success it
// also records the time, which handleAnthropicOAuthTokenRevoked uses to stop a
// refresh -> revoked -> refresh loop.
func (s *TokenRefreshService) clearClaudeForceTokenRefresh(ctx context.Context, account *Account, refreshed bool) {
	if s == nil || account == nil || !accountNeedsClaudeForceTokenRefresh(account) {
		return
	}
	updates := clearClaudeForceTokenRefreshExtra()
	outcome := "non_retryable"
	if refreshed {
		updates[claudeForceTokenRefreshedAtExtraKey] = time.Now().UTC().Format(time.RFC3339)
		outcome = "success"
	}
	if err := s.accountRepo.UpdateExtra(ctx, account.ID, updates); err != nil {
		slog.Warn("token_refresh.clear_claude_force_refresh_failed",
			"account_id", account.ID,
			"outcome", outcome,
			"error", err,
		)
		return
	}
	mergeAccountExtra(account, updates)
	slog.Info("token_refresh.cleared_claude_force_refresh",
		"account_id", account.ID,
		"outcome", outcome,
	)
}
