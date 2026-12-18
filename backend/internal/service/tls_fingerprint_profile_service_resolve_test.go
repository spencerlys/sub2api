package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
)

func newTLSServiceWithProfiles(ids ...int64) *TLSFingerprintProfileService {
	svc := &TLSFingerprintProfileService{localCache: map[int64]*model.TLSFingerprintProfile{}}
	for _, id := range ids {
		svc.localCache[id] = &model.TLSFingerprintProfile{ID: id, Name: "p" + string(rune('a'+id)), CipherSuites: []uint16{uint16(0x1300 + id)}}
	}
	return svc
}

func randomModeAccount(id int64) *Account {
	return &Account{ID: id, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Extra: map[string]any{
		"enable_tls_fingerprint":     true,
		"tls_fingerprint_profile_id": float64(-1),
	}}
}

func TestResolveTLSProfile_RandomModeIsStablePerAccount(t *testing.T) {
	svc := newTLSServiceWithProfiles(1, 2, 3, 4, 5)
	seen := map[string]bool{}
	for accountID := int64(1); accountID <= 64; accountID++ {
		acc := randomModeAccount(accountID)
		first := svc.ResolveTLSProfile(acc)
		require.NotNil(t, first)
		for i := 0; i < 20; i++ {
			require.Equal(t, first.Name, svc.ResolveTLSProfile(acc).Name, "account %d changed profile between calls", accountID)
		}
		seen[first.Name] = true
	}
	require.Greater(t, len(seen), 1, "random mode should still spread accounts across profiles")
}

type failingTLSProfileRepo struct {
	TLSFingerprintProfileRepository
}

func (failingTLSProfileRepo) List(context.Context) ([]*model.TLSFingerprintProfile, error) {
	return nil, errors.New("db down")
}

func TestTLSProfileReloadFailureKeepsBoundProfiles(t *testing.T) {
	svc := newTLSServiceWithProfiles(7)
	svc.repo = failingTLSProfileRepo{}
	svc.invalidateAndNotify(context.Background())

	acc := &Account{ID: 9, Platform: PlatformAnthropic, Type: AccountTypeOAuth, Extra: map[string]any{
		"enable_tls_fingerprint":     true,
		"tls_fingerprint_profile_id": float64(7),
	}}
	p := svc.ResolveTLSProfile(acc)
	require.NotNil(t, p)
	require.Equal(t, "ph", p.Name, "a failed reload must not silently switch bound accounts to the built-in default")
}

// ---- Built-in selection: gateway.tls_fingerprint.next_account_ids ----------

func withNextAccounts(svc *TLSFingerprintProfileService, entries ...string) *TLSFingerprintProfileService {
	svc.nextBuiltinAccounts, _ = config.ParseAccountIDSet(entries)
	return svc
}

func tlsAccount(id int64, platform, accType string, extra map[string]any) *Account {
	return &Account{ID: id, Platform: platform, Type: accType, Extra: extra}
}

func fpOn() map[string]any { return map[string]any{"enable_tls_fingerprint": true} }

func fpBound(profileID float64) map[string]any {
	return map[string]any{"enable_tls_fingerprint": true, "tls_fingerprint_profile_id": profileID}
}

// productionBuiltin is exactly what ResolveTLSProfile returned for accounts
// without a bound profile before the next-account list existed.
func productionBuiltin() *tlsfingerprint.Profile {
	return &tlsfingerprint.Profile{Name: "Built-in Default (Node.js 24.x)"}
}

func TestResolveTLSProfile_NextAccountSelectionRules(t *testing.T) {
	const listed, unlisted int64 = 1201, 1202
	svc := withNextAccounts(newTLSServiceWithProfiles(7), "1201")
	empty := withNextAccounts(&TLSFingerprintProfileService{localCache: map[int64]*model.TLSFingerprintProfile{}}, "1201")

	cases := []struct {
		name    string
		svc     *TLSFingerprintProfileService
		account *Account
		want    *tlsfingerprint.Profile // nil: no fingerprint
	}{
		{"listed, fingerprint on, no profile", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, fpOn()), tlsfingerprint.ClaudeCodeProfile()},
		{"unlisted, fingerprint on, no profile", svc, tlsAccount(unlisted, PlatformAnthropic, AccountTypeOAuth, fpOn()), productionBuiltin()},
		{"listed, fingerprint off", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, map[string]any{"enable_tls_fingerprint": false}), nil},
		{"listed, no extra", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, nil), nil},
		{"listed, Bedrock", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeBedrock, fpOn()), nil},
		{"listed, Antigravity", svc, tlsAccount(listed, PlatformAntigravity, AccountTypeOAuth, fpOn()), nil},
		{"listed, bound custom profile wins", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, fpBound(7)), svc.GetProfileByID(7)},
		{"unlisted, bound custom profile", svc, tlsAccount(unlisted, PlatformAnthropic, AccountTypeOAuth, fpBound(7)), svc.GetProfileByID(7)},
		{"listed, random mode picks a custom profile", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, fpBound(-1)), svc.GetProfileByID(7)},
		{"listed, bound profile missing falls back to its built-in", svc, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, fpBound(99)), tlsfingerprint.ClaudeCodeProfile()},
		{"unlisted, bound profile missing falls back to its built-in", svc, tlsAccount(unlisted, PlatformAnthropic, AccountTypeOAuth, fpBound(99)), productionBuiltin()},
		{"listed, random mode without profiles", empty, tlsAccount(listed, PlatformAnthropic, AccountTypeOAuth, fpBound(-1)), tlsfingerprint.ClaudeCodeProfile()},
		{"unlisted, random mode without profiles", empty, tlsAccount(unlisted, PlatformAnthropic, AccountTypeOAuth, fpBound(-1)), productionBuiltin()},
		{"listed, other platform", svc, tlsAccount(listed, PlatformOpenAI, AccountTypeOAuth, fpOn()), tlsfingerprint.ClaudeCodeProfile()},
		{"unlisted, other platform", svc, tlsAccount(unlisted, PlatformOpenAI, AccountTypeAPIKey, fpOn()), productionBuiltin()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.svc.ResolveTLSProfile(tc.account))
		})
	}
}

func TestResolveTLSProfile_StarSelectsEveryAccountWithoutABoundProfile(t *testing.T) {
	svc := withNextAccounts(newTLSServiceWithProfiles(7), "*")
	for _, id := range []int64{1, 1202, 987654} {
		require.Equal(t, tlsfingerprint.ClaudeCodeProfile(), svc.ResolveTLSProfile(tlsAccount(id, PlatformAnthropic, AccountTypeOAuth, fpOn())))
		require.Equal(t, svc.GetProfileByID(7), svc.ResolveTLSProfile(tlsAccount(id, PlatformAnthropic, AccountTypeOAuth, fpBound(7))))
		require.Nil(t, svc.ResolveTLSProfile(tlsAccount(id, PlatformAnthropic, AccountTypeBedrock, fpOn())))
		require.Nil(t, svc.ResolveTLSProfile(tlsAccount(id, PlatformAntigravity, AccountTypeOAuth, fpOn())))
		require.Nil(t, svc.ResolveTLSProfile(tlsAccount(id, PlatformAnthropic, AccountTypeOAuth, nil)))
	}
}

// Every account that is not on the list resolves exactly as it did before the
// list existed, whatever its configuration, including random-mode bucketing.
func TestResolveTLSProfile_UnlistedAccountsUnchanged(t *testing.T) {
	before := newTLSServiceWithProfiles(1, 2, 3, 4, 5) // no list: production behaviour
	after := withNextAccounts(newTLSServiceWithProfiles(1, 2, 3, 4, 5), "3, 17, 40")
	listed := map[int64]bool{3: true, 17: true, 40: true}

	extras := []map[string]any{
		nil,
		{"enable_tls_fingerprint": false},
		fpOn(),
		fpBound(2),
		fpBound(99),
		fpBound(-1),
	}
	platforms := []struct{ platform, accType string }{
		{PlatformAnthropic, AccountTypeOAuth},
		{PlatformAnthropic, AccountTypeSetupToken},
		{PlatformAnthropic, AccountTypeAPIKey},
		{PlatformAnthropic, AccountTypeBedrock},
		{PlatformAntigravity, AccountTypeOAuth},
		{PlatformOpenAI, AccountTypeOAuth},
		{PlatformGemini, AccountTypeAPIKey},
	}
	for id := int64(1); id <= 48; id++ {
		for _, p := range platforms {
			for _, extra := range extras {
				acc := tlsAccount(id, p.platform, p.accType, extra)
				got, want := after.ResolveTLSProfile(acc), before.ResolveTLSProfile(acc)
				if listed[id] && want != nil && want.Name == BuiltinDefaultTLSProfileName {
					require.Equal(t, tlsfingerprint.ClaudeCodeProfile(), got, "listed account %d", id)
					continue
				}
				require.Equal(t, want, got, "account %d %s/%s extra=%v", id, p.platform, p.accType, extra)
				if want != nil && want.Name == BuiltinDefaultTLSProfileName {
					require.Equal(t, productionBuiltin(), got)
				}
			}
		}
	}
}

func TestResolveTLSProfile_ZeroValueServiceUsesDefaultBuiltin(t *testing.T) {
	acc := tlsAccount(1201, PlatformAnthropic, AccountTypeOAuth, fpOn())
	require.Equal(t, productionBuiltin(), (&TLSFingerprintProfileService{}).ResolveTLSProfile(acc))
	var nilSvc *TLSFingerprintProfileService
	require.Nil(t, nilSvc.ResolveTLSProfile(acc))
}

type emptyTLSProfileRepo struct {
	TLSFingerprintProfileRepository
}

func (emptyTLSProfileRepo) List(context.Context) ([]*model.TLSFingerprintProfile, error) {
	return nil, nil
}

func TestNewTLSFingerprintProfileService_ReadsNextAccountList(t *testing.T) {
	acc := func(id int64) *Account { return tlsAccount(id, PlatformAnthropic, AccountTypeOAuth, fpOn()) }

	cfg := &config.Config{}
	cfg.Gateway.TLSFingerprint.NextAccountIDs = []string{"1201, not-an-id", "1203"}
	svc := NewTLSFingerprintProfileService(emptyTLSProfileRepo{}, nil, cfg)
	require.Equal(t, tlsfingerprint.ClaudeCodeProfileName, svc.ResolveTLSProfile(acc(1201)).Name)
	require.Equal(t, tlsfingerprint.ClaudeCodeProfileName, svc.ResolveTLSProfile(acc(1203)).Name)
	require.Equal(t, productionBuiltin(), svc.ResolveTLSProfile(acc(1202)))

	for _, c := range []*config.Config{nil, {}} {
		svc := NewTLSFingerprintProfileService(emptyTLSProfileRepo{}, nil, c)
		require.Equal(t, productionBuiltin(), svc.ResolveTLSProfile(acc(1201)))
	}
}

func TestTLSProfileLogName(t *testing.T) {
	require.Equal(t, "off", TLSProfileLogName(nil))
	require.Equal(t, "unnamed", TLSProfileLogName(&tlsfingerprint.Profile{}))
	require.Equal(t, "Built-in Default (Node.js 24.x)", TLSProfileLogName(productionBuiltin()))
	require.Equal(t, "Built-in Claude Code 2.1.352", TLSProfileLogName(tlsfingerprint.ClaudeCodeProfile()))
}

// Random mode must keep each account on one profile, and adding a profile may only
// move the accounts that now prefer the new one (rendezvous hashing), not reshuffle
// the fleet the way a modulo bucket does.
func TestStableAccountProfileIndex_AddingProfileMovesFewAccounts(t *testing.T) {
	mk := func(ids ...int64) []*model.TLSFingerprintProfile {
		out := make([]*model.TLSFingerprintProfile, 0, len(ids))
		for _, id := range ids {
			out = append(out, &model.TLSFingerprintProfile{ID: id})
		}
		return out
	}
	four := mk(1, 2, 3, 4)
	five := mk(1, 2, 3, 4, 5)
	reversed := mk(4, 3, 2, 1)

	const accounts = 4000
	moved, toNew := 0, 0
	used := map[int64]int{}
	for id := int64(1); id <= accounts; id++ {
		before := four[stableAccountProfileIndex(id, four)].ID
		require.Equal(t, before, reversed[stableAccountProfileIndex(id, reversed)].ID, "order of the profile list must not matter")
		used[before]++
		after := five[stableAccountProfileIndex(id, five)].ID
		if after != before {
			moved++
			if after == 5 {
				toNew++
			}
		}
	}
	require.Len(t, used, 4, "accounts spread over every profile")
	require.Equal(t, moved, toNew, "accounts only move to the new profile")
	require.InDelta(t, accounts/5, moved, accounts/20, "about 1/n of accounts move")
}
