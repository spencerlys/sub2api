package config

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAccountIDSet(t *testing.T) {
	cases := []struct {
		name        string
		entries     []string
		contains    []int64
		notContains []int64
		all         bool
		empty       bool
		invalid     []string
		str         string
	}{
		{name: "nil is nobody", entries: nil, notContains: []int64{0, 1, 12}, empty: true},
		{name: "blank entries are nobody", entries: []string{"", " ", ",", " , "}, notContains: []int64{1}, empty: true},
		{name: "single ID", entries: []string{"12"}, contains: []int64{12}, notContains: []int64{0, 1, 120, 21}, str: "12"},
		{name: "comma-separated with spaces", entries: []string{" 34, 12 ,,56 "}, contains: []int64{12, 34, 56}, notContains: []int64{78}, str: "12,34,56"},
		{name: "list entries each comma-separated", entries: []string{"12", "34,56"}, contains: []int64{12, 34, 56}, str: "12,34,56"},
		{name: "duplicates collapse", entries: []string{"12,12", "12"}, contains: []int64{12}, str: "12"},
		{name: "star is everyone", entries: []string{"*"}, contains: []int64{0, 1, 12, 1 << 40}, all: true, str: "*"},
		{name: "star wins over IDs", entries: []string{"12, *"}, contains: []int64{12, 99}, all: true, str: "*"},
		{
			name:        "invalid entries are reported and ignored",
			entries:     []string{"12, abc, -3, 0, 1.5, 9999999999999999999, 34 56, 78"},
			contains:    []int64{12, 78},
			notContains: []int64{0, 3, 34, 56},
			invalid:     []string{"abc", "-3", "0", "1.5", "9999999999999999999", "34 56"},
			str:         "12,78",
		},
		{name: "only invalid entries is nobody", entries: []string{"all", "none"}, empty: true, invalid: []string{"all", "none"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set, invalid := ParseAccountIDSet(tc.entries)
			require.Equal(t, tc.invalid, invalid)
			require.Equal(t, tc.all, set.All())
			require.Equal(t, tc.empty, set.Empty())
			require.Equal(t, tc.str, set.String())
			for _, id := range tc.contains {
				require.True(t, set.Contains(id), "want %d selected", id)
			}
			for _, id := range tc.notContains {
				require.False(t, set.Contains(id), "want %d not selected", id)
			}
		})
	}
}

func TestAccountIDSetZeroValueSelectsNobody(t *testing.T) {
	var set AccountIDSet
	require.True(t, set.Empty())
	require.False(t, set.All())
	require.False(t, set.Contains(1))
	require.Equal(t, "", set.String())
	require.True(t, TLSFingerprintConfig{}.NextAccounts().Empty())
}

func captureSlog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func TestLoadTLSFingerprintNextAccountIDs(t *testing.T) {
	t.Run("default is nobody", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		cfg, err := Load()
		require.NoError(t, err)
		require.Empty(t, cfg.Gateway.TLSFingerprint.NextAccountIDs)
		require.True(t, cfg.Gateway.TLSFingerprint.NextAccounts().Empty())
	})

	t.Run("environment variable, comma-separated", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		t.Setenv("GATEWAY_TLS_FINGERPRINT_NEXT_ACCOUNT_IDS", "12, 34")
		cfg, err := Load()
		require.NoError(t, err)
		next := cfg.Gateway.TLSFingerprint.NextAccounts()
		require.Equal(t, "12,34", next.String())
		require.False(t, next.Contains(56))
	})

	t.Run("environment variable star", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		t.Setenv("GATEWAY_TLS_FINGERPRINT_NEXT_ACCOUNT_IDS", "*")
		cfg, err := Load()
		require.NoError(t, err)
		require.True(t, cfg.Gateway.TLSFingerprint.NextAccounts().All())
	})

	t.Run("empty environment variable is nobody", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		t.Setenv("GATEWAY_TLS_FINGERPRINT_NEXT_ACCOUNT_IDS", "")
		cfg, err := Load()
		require.NoError(t, err)
		require.True(t, cfg.Gateway.TLSFingerprint.NextAccounts().Empty())
	})

	t.Run("invalid entries warn at startup and do not fail it", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		logs := captureSlog(t)
		t.Setenv("GATEWAY_TLS_FINGERPRINT_NEXT_ACCOUNT_IDS", "12,abc,-4")
		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "12", cfg.Gateway.TLSFingerprint.NextAccounts().String())
		require.Contains(t, logs.String(), "gateway.tls_fingerprint.next_account_ids")
		require.Contains(t, logs.String(), "abc")
		require.Contains(t, logs.String(), "-4")
	})

	t.Run("valid list does not warn", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		logs := captureSlog(t)
		t.Setenv("GATEWAY_TLS_FINGERPRINT_NEXT_ACCOUNT_IDS", "12")
		_, err := Load()
		require.NoError(t, err)
		require.NotContains(t, logs.String(), "next_account_ids")
	})

	for name, yaml := range map[string]string{
		"config file string": "gateway:\n  tls_fingerprint:\n    next_account_ids: \"12,34\"\n",
		"config file list":   "gateway:\n  tls_fingerprint:\n    next_account_ids: [12, \"34\"]\n",
	} {
		t.Run(name, func(t *testing.T) {
			resetViperWithJWTSecret(t)
			configFile := filepath.Join(t.TempDir(), "config.yaml")
			require.NoError(t, os.WriteFile(configFile, []byte(yaml), 0o600))
			t.Setenv("CONFIG_FILE", configFile)
			cfg, err := Load()
			require.NoError(t, err)
			require.Equal(t, "12,34", cfg.Gateway.TLSFingerprint.NextAccounts().String())
		})
	}

	t.Run("config file single number", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		configFile := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(configFile, []byte("gateway:\n  tls_fingerprint:\n    next_account_ids: 12\n"), 0o600))
		t.Setenv("CONFIG_FILE", configFile)
		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, "12", cfg.Gateway.TLSFingerprint.NextAccounts().String())
	})
}
