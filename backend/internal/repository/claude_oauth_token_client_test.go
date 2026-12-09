package repository

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/oauth"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/imroc/req/v3"
	"github.com/stretchr/testify/require"
)

// helloSummary extracts cipher suites, supported groups and ALPN from a raw
// ClientHello read off a local listener.
type helloSummary struct {
	ciphers []uint16
	groups  []uint16
	alpn    []string
}

func readHelloSummary(c net.Conn) (helloSummary, error) {
	var hs []byte
	hdr := make([]byte, 5)
	for {
		if _, err := io.ReadFull(c, hdr); err != nil {
			return helloSummary{}, err
		}
		if hdr[0] != 22 {
			return helloSummary{}, fmt.Errorf("expected a TLS handshake record, got type %d", hdr[0])
		}
		rec := make([]byte, binary.BigEndian.Uint16(hdr[3:]))
		if _, err := io.ReadFull(c, rec); err != nil {
			return helloSummary{}, err
		}
		hs = append(hs, rec...)
		if len(hs) >= 4 && len(hs) >= 4+(int(hs[1])<<16|int(hs[2])<<8|int(hs[3])) {
			break
		}
	}
	if hs[0] != 1 {
		return helloSummary{}, errors.New("expected ClientHello")
	}
	b := hs[4:]
	p := 2 + 32
	p += 1 + int(b[p])
	cl := int(binary.BigEndian.Uint16(b[p:]))
	p += 2
	var out helloSummary
	for i := 0; i < cl; i += 2 {
		out.ciphers = append(out.ciphers, binary.BigEndian.Uint16(b[p+i:]))
	}
	p += cl
	p += 1 + int(b[p])
	end := p + 2 + int(binary.BigEndian.Uint16(b[p:]))
	p += 2
	for p+4 <= end {
		typ := binary.BigEndian.Uint16(b[p:])
		l := int(binary.BigEndian.Uint16(b[p+2:]))
		data := b[p+4 : p+4+l]
		p += 4 + l
		switch typ {
		case 10:
			for i := 2; i+1 < len(data); i += 2 {
				out.groups = append(out.groups, binary.BigEndian.Uint16(data[i:]))
			}
		case 16:
			for i := 2; i < len(data); {
				n := int(data[i])
				out.alpn = append(out.alpn, string(data[i+1:i+1+n]))
				i += 1 + n
			}
		}
	}
	return out, nil
}

// startHelloListener accepts one TLS connection on loopback, records its
// ClientHello and closes it (the handshake never completes). It returns the
// token URL to point the OAuth client at.
func startHelloListener(t *testing.T) (string, <-chan helloSummary) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	got := make(chan helloSummary, 1)
	go func() {
		defer close(got)
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		if h, err := readHelloSummary(c); err == nil {
			got <- h
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return "https://localhost:" + port + "/v1/oauth/token", got
}

func waitHello(t *testing.T, got <-chan helloSummary) helloSummary {
	t.Helper()
	select {
	case h, ok := <-got:
		require.True(t, ok, "no ClientHello captured")
		return h
	case <-time.After(5 * time.Second):
		t.Fatal("no ClientHello captured")
	}
	return helloSummary{}
}

// countingFactory wraps a client factory, counts its uses and keeps the client
// on loopback regardless of HTTP(S)_PROXY.
func countingFactory(calls *atomic.Int32, f func(string) (*req.Client, error)) func(string) (*req.Client, error) {
	return func(p string) (*req.Client, error) {
		calls.Add(1)
		c, err := f(p)
		if err == nil {
			c.SetProxy(nil)
		}
		return c, err
	}
}

func nextAccounts(entries ...string) config.AccountIDSet {
	set, _ := config.ParseAccountIDSet(entries)
	return set
}

var claudeCodeCiphers = []uint16{0x1301, 0x1302, 0x1303, 0xc02b, 0xc02f, 0xc02c, 0xc030, 0xcca9, 0xcca8, 0xc009, 0xc013, 0xc00a, 0xc014, 0x009c, 0x009d, 0x002f, 0x0035}

func isGREASEValue(v uint16) bool { return v&0x0f0f == 0x0a0a && v>>8 == v&0xff }

func TestClaudeTokenClientDoesNotImpersonateChrome(t *testing.T) {
	client, err := createTokenReqClient("")
	require.NoError(t, err)
	for _, h := range []string{"sec-ch-ua", "sec-fetch-mode", "upgrade-insecure-requests", "accept-language", "user-agent"} {
		require.Empty(t, client.Headers.Get(h), "token client must not inject browser header %s", h)
	}
	require.NotNil(t, client.GetTransport().TLSHandshakeContext, "token client must use the fingerprint handshake")

	// The browser-flow client keeps its Chrome impersonation (claude.ai web endpoints).
	browser, err := createReqClient("")
	require.NoError(t, err)
	require.NotEmpty(t, browser.Headers.Get("sec-ch-ua"))
}

// A refresh for an account on gateway.tls_fingerprint.next_account_ids goes
// through the CLI-fingerprint client: Claude Code 2.1.337 ClientHello, HTTP/1.1.
// The account ID travels from OAuthService.RefreshAccountToken in the context.
func TestClaudeTokenRefresh_ListedAccountUsesCLIClient(t *testing.T) {
	tokenURL, got := startHelloListener(t)
	var browserCalls, cliCalls atomic.Int32
	client := &claudeOAuthService{
		tokenURL:            tokenURL,
		clientFactory:       countingFactory(&browserCalls, createReqClient),
		tokenClientFactory:  countingFactory(&cliCalls, createTokenReqClient),
		tokenClientAccounts: nextAccounts("1201, 1203"),
	}
	svc := service.NewOAuthService(nil, client)
	defer svc.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := svc.RefreshAccountToken(ctx, &service.Account{ID: 1201, Credentials: map[string]any{"refresh_token": "rt-test"}})
	require.Error(t, err, "capture listener never completes the handshake")

	h := waitHello(t, got)
	require.Equal(t, claudeCodeCiphers, h.ciphers)
	require.Equal(t, []uint16{0x11ec, 0x001d, 0x0017, 0x0018}, h.groups)
	require.Equal(t, []string{"http/1.1"}, h.alpn)
	require.EqualValues(t, 1, cliCalls.Load())
	require.Zero(t, browserCalls.Load(), "a listed account must not refresh with the Chrome-impersonating client")
}

// A refresh for any other account goes through the same claude.ai browser
// client as before the list existed (req's Chrome impersonation: GREASE, h2).
func TestClaudeTokenRefresh_UnlistedAccountKeepsBrowserClient(t *testing.T) {
	for name, list := range map[string]config.AccountIDSet{
		"other accounts listed": nextAccounts("1201"),
		"empty list":            {},
	} {
		t.Run(name, func(t *testing.T) {
			tokenURL, got := startHelloListener(t)
			var browserCalls, cliCalls atomic.Int32
			client := &claudeOAuthService{
				tokenURL:            tokenURL,
				clientFactory:       countingFactory(&browserCalls, createReqClient),
				tokenClientFactory:  countingFactory(&cliCalls, createTokenReqClient),
				tokenClientAccounts: list,
			}
			svc := service.NewOAuthService(nil, client)
			defer svc.Stop()

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_, err := svc.RefreshAccountToken(ctx, &service.Account{ID: 1202, Credentials: map[string]any{"refresh_token": "rt-test"}})
			require.Error(t, err, "capture listener never completes the handshake")

			h := waitHello(t, got)
			require.Equal(t, []string{"h2", "http/1.1"}, h.alpn, "unlisted accounts keep the Chrome ALPN")
			require.NotEmpty(t, h.ciphers)
			require.True(t, isGREASEValue(h.ciphers[0]), "unlisted accounts keep the Chrome (GREASE) ClientHello, got ciphers %x", h.ciphers)
			require.NotEqual(t, claudeCodeCiphers, h.ciphers)
			require.EqualValues(t, 1, browserCalls.Load())
			require.Zero(t, cliCalls.Load(), "an unlisted account must not use the CLI-fingerprint client")
		})
	}
}

// Client selection for every token-endpoint call, without any network I/O.
func TestClaudeTokenClientSelection(t *testing.T) {
	tokenOK := newInProcessTransport(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(oauth.TokenResponse{AccessToken: "at", TokenType: "bearer", ExpiresIn: 28800})
	}), nil)
	fake := func(calls *atomic.Int32) func(string) (*req.Client, error) {
		return func(string) (*req.Client, error) {
			calls.Add(1)
			return newTestReqClient(tokenOK), nil
		}
	}
	withAccount := func(id int64) context.Context {
		return service.WithClaudeOAuthAccountID(context.Background(), id)
	}

	cases := []struct {
		name    string
		list    config.AccountIDSet
		ctx     context.Context
		exch    bool // ExchangeCodeForToken instead of RefreshToken
		wantCLI bool
	}{
		{"refresh, listed", nextAccounts("1201"), withAccount(1201), false, true},
		{"refresh, unlisted", nextAccounts("1201"), withAccount(1202), false, false},
		{"refresh, no account in context", nextAccounts("1201"), context.Background(), false, false},
		{"refresh, empty list", config.AccountIDSet{}, withAccount(1201), false, false},
		{"refresh, star", nextAccounts("*"), withAccount(1202), false, true},
		{"exchange for a new account, listed IDs only", nextAccounts("1201"), context.Background(), true, false},
		{"exchange for a new account, empty list", config.AccountIDSet{}, context.Background(), true, false},
		{"exchange for a new account, star", nextAccounts("*"), context.Background(), true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var browserCalls, cliCalls atomic.Int32
			client := &claudeOAuthService{
				tokenURL:            "http://in-process/token",
				clientFactory:       fake(&browserCalls),
				tokenClientFactory:  fake(&cliCalls),
				tokenClientAccounts: tc.list,
			}
			var err error
			if tc.exch {
				_, err = client.ExchangeCodeForToken(tc.ctx, "code", "verifier", "", "", false)
			} else {
				_, err = client.RefreshToken(tc.ctx, "rt", "")
			}
			require.NoError(t, err)
			if tc.wantCLI {
				require.EqualValues(t, 1, cliCalls.Load())
				require.Zero(t, browserCalls.Load())
			} else {
				require.EqualValues(t, 1, browserCalls.Load())
				require.Zero(t, cliCalls.Load())
			}
		})
	}
}

func TestNewClaudeOAuthClientReadsNextAccountList(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.TLSFingerprint.NextAccountIDs = []string{"1201"}
	c, ok := NewClaudeOAuthClient(cfg).(*claudeOAuthService)
	require.True(t, ok)
	require.True(t, c.useCLITokenClient(service.WithClaudeOAuthAccountID(context.Background(), 1201)))
	require.False(t, c.useCLITokenClient(service.WithClaudeOAuthAccountID(context.Background(), 1202)))
	require.False(t, c.useCLITokenClient(context.Background()))

	for _, cfg := range []*config.Config{nil, {}} {
		c, ok := NewClaudeOAuthClient(cfg).(*claudeOAuthService)
		require.True(t, ok)
		require.False(t, c.useCLITokenClient(service.WithClaudeOAuthAccountID(context.Background(), 1201)))
	}
}
