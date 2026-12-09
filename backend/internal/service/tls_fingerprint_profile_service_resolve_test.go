package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/model"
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
