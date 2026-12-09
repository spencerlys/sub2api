package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Background refreshes whose attempts all fail without an HTTP response from
// the token endpoint (dead proxy, connection refused, DNS failure) back off per
// account instead of retrying every cycle: the next attempt is no sooner than
// 15m, 30m, 1h, 2h, 4h, then every 6h, and each such attempt is a single try
// without inner retries. The account stays active; the reason and the next
// attempt time are its temp-unschedulable reason until then.
//
// The state is in-process and bounded. An account's entry is dropped on a
// successful refresh, on a permanent rejection, when its refresh_token or proxy
// changes, and after 24h without a new failure; a restart clears all of it. A
// refresh failure that did get an HTTP response restarts the ladder and keeps
// today's 10-minute retry cooldown.
const (
	tokenRefreshNetworkBackoffBase         = 15 * time.Minute
	tokenRefreshNetworkBackoffMax          = 6 * time.Hour
	tokenRefreshBackoffEntryTTL            = 24 * time.Hour
	tokenRefreshBackoffMaxEntries          = 10000
	tokenRefreshNetworkBackoffReasonPrefix = "token refresh network error"
)

type tokenRefreshBackoffEntry struct {
	fingerprint     string
	networkFailures int       // consecutive runs that failed at the network layer only
	next            time.Time // no attempt before this while the account is held
	updatedAt       time.Time
}

type tokenRefreshBackoff struct {
	mu      sync.Mutex
	entries map[int64]*tokenRefreshBackoffEntry
}

// isTokenRefreshNetworkError reports whether a refresh attempt failed before
// any HTTP response arrived. Attempt and cycle timeouts are excluded (a slow
// token endpoint looks the same), except when dialing the proxy itself timed out.
func isTokenRefreshNetworkError(err error) bool {
	if err == nil {
		return false
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && (opErr.Op == "proxyconnect" || strings.HasPrefix(opErr.Op, "socks")) {
		return true
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var dnsErr *net.DNSError
	return errors.As(err, &opErr) || errors.As(err, &dnsErr)
}

func tokenRefreshNetworkBackoffDelay(failures int) time.Duration {
	delay := tokenRefreshNetworkBackoffBase
	for i := 1; i < failures && delay < tokenRefreshNetworkBackoffMax; i++ {
		delay *= 2
	}
	return min(delay, tokenRefreshNetworkBackoffMax)
}

// tokenRefreshBackoffFingerprint identifies what a refresh attempt depends on
// locally: the refresh token and the proxy (assignment and endpoint).
func tokenRefreshBackoffFingerprint(account *Account) string {
	h := sha256.New()
	h.Write([]byte(account.GetCredential("refresh_token")))
	if account.ProxyID != nil {
		h.Write([]byte{0})
		h.Write([]byte(strconv.FormatInt(*account.ProxyID, 10)))
		if account.Proxy != nil && account.Proxy.ID == *account.ProxyID {
			h.Write([]byte{0})
			h.Write([]byte(account.Proxy.URL()))
		}
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum[:16])
}

// liveLocked returns the account's entry, dropping it when its fingerprint no
// longer matches (changed=true) or it went stale.
func (b *tokenRefreshBackoff) liveLocked(accountID int64, fingerprint string, now time.Time) (entry *tokenRefreshBackoffEntry, changed bool) {
	entry = b.entries[accountID]
	if entry == nil {
		return nil, false
	}
	if entry.fingerprint != fingerprint {
		delete(b.entries, accountID)
		return nil, true
	}
	if now.Sub(entry.updatedAt) > tokenRefreshBackoffEntryTTL {
		delete(b.entries, accountID)
		return nil, false
	}
	return entry, false
}

// hold reports whether a candidate must be skipped this cycle, and whether its
// refresh_token or proxy changed since the last failure. The skip only holds
// while the account is still temp-unschedulable, so clearing that state (for
// example from the admin UI) allows an attempt right away.
func (b *tokenRefreshBackoff) hold(account *Account, now time.Time) (skip, changed bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.entries[account.ID] == nil {
		return false, false
	}
	entry, changed := b.liveLocked(account.ID, tokenRefreshBackoffFingerprint(account), now)
	if entry == nil {
		return false, changed
	}
	held := account.TempUnschedulableUntil != nil && now.Before(*account.TempUnschedulableUntil)
	return held && now.Before(entry.next), false
}

func (b *tokenRefreshBackoff) networkFailures(accountID int64, fingerprint string, now time.Time) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if entry, _ := b.liveLocked(accountID, fingerprint, now); entry != nil {
		return entry.networkFailures
	}
	return 0
}

func (b *tokenRefreshBackoff) recordNetworkFailure(accountID int64, fingerprint string, now time.Time) (int, time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	entry := b.upsertLocked(accountID, fingerprint, now)
	entry.networkFailures++
	entry.next = now.Add(tokenRefreshNetworkBackoffDelay(entry.networkFailures))
	return entry.networkFailures, entry.next
}

// recordRetryCooldown records a failure that got an HTTP response: the ladder
// restarts and the next attempt follows the ordinary retry cooldown.
func (b *tokenRefreshBackoff) recordRetryCooldown(accountID int64, fingerprint string, now, next time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	entry := b.upsertLocked(accountID, fingerprint, now)
	entry.networkFailures = 0
	entry.next = next
}

func (b *tokenRefreshBackoff) reset(accountID int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.entries, accountID)
}

func (b *tokenRefreshBackoff) upsertLocked(accountID int64, fingerprint string, now time.Time) *tokenRefreshBackoffEntry {
	if b.entries == nil {
		b.entries = make(map[int64]*tokenRefreshBackoffEntry)
	}
	entry, _ := b.liveLocked(accountID, fingerprint, now)
	if entry == nil {
		if len(b.entries) >= tokenRefreshBackoffMaxEntries {
			b.pruneLocked(now)
		}
		entry = &tokenRefreshBackoffEntry{fingerprint: fingerprint}
		b.entries[accountID] = entry
	}
	entry.updatedAt = now
	return entry
}

// pruneLocked drops stale entries and, if still full, the least recently updated one.
func (b *tokenRefreshBackoff) pruneLocked(now time.Time) {
	var oldestID int64
	var oldest time.Time
	for id, entry := range b.entries {
		if now.Sub(entry.updatedAt) > tokenRefreshBackoffEntryTTL {
			delete(b.entries, id)
			continue
		}
		if oldest.IsZero() || entry.updatedAt.Before(oldest) {
			oldestID, oldest = id, entry.updatedAt
		}
	}
	if len(b.entries) >= tokenRefreshBackoffMaxEntries && !oldest.IsZero() {
		delete(b.entries, oldestID)
	}
}

// refreshBackoffSkip is consulted for every refreshable candidate. It skips an
// account that is backing off, and when the account's refresh_token or proxy
// changed it drops the backoff and lifts the hold the backoff put on it.
func (s *TokenRefreshService) refreshBackoffSkip(ctx context.Context, account *Account) bool {
	if account == nil || account.IsGrokOAuth() {
		return false
	}
	now := time.Now()
	skip, changed := s.refreshBackoff.hold(account, now)
	if skip {
		slog.Debug("token_refresh.network_backoff_skip", "account_id", account.ID)
		return true
	}
	if !changed {
		return false
	}
	slog.Info("token_refresh.network_backoff_reset", "account_id", account.ID, "reason", "credentials_or_proxy_changed")
	if account.TempUnschedulableUntil == nil || !now.Before(*account.TempUnschedulableUntil) ||
		!strings.HasPrefix(account.TempUnschedulableReason, tokenRefreshNetworkBackoffReasonPrefix) {
		return false
	}
	if err := s.accountRepo.ClearTempUnschedulable(ctx, account.ID); err != nil {
		slog.Warn("token_refresh.clear_network_backoff_hold_failed", "account_id", account.ID, "error", err)
		return false
	}
	account.TempUnschedulableUntil = nil
	account.TempUnschedulableReason = ""
	s.notifyAccountSchedulingBlockCleared(account.ID)
	if s.tempUnschedCache != nil {
		if err := s.tempUnschedCache.DeleteTempUnsched(ctx, account.ID); err != nil {
			slog.Warn("token_refresh.clear_temp_unsched_cache_failed", "account_id", account.ID, "error", err)
		}
	}
	return false
}
