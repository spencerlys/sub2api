package repository

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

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

func readHelloSummary(t *testing.T, c net.Conn) helloSummary {
	t.Helper()
	var hs []byte
	hdr := make([]byte, 5)
	for {
		_, err := io.ReadFull(c, hdr)
		require.NoError(t, err)
		require.Equal(t, byte(22), hdr[0], "expected a TLS handshake record")
		rec := make([]byte, binary.BigEndian.Uint16(hdr[3:]))
		_, err = io.ReadFull(c, rec)
		require.NoError(t, err)
		hs = append(hs, rec...)
		if len(hs) >= 4 && len(hs) >= 4+(int(hs[1])<<16|int(hs[2])<<8|int(hs[3])) {
			break
		}
	}
	require.Equal(t, byte(1), hs[0], "expected ClientHello")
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
	return out
}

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

func TestClaudeTokenRefreshSendsClaudeCodeClientHello(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	got := make(chan helloSummary, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		got <- readHelloSummary(t, c)
	}()

	_, port, _ := net.SplitHostPort(ln.Addr().String())
	svc := &claudeOAuthService{
		tokenURL: "https://localhost:" + port + "/v1/oauth/token",
		clientFactory: func(string) (*req.Client, error) {
			t.Fatal("token refresh must not use the Chrome-impersonating browser client")
			return nil, nil
		},
		tokenClientFactory: func(p string) (*req.Client, error) {
			c, err := createTokenReqClient(p)
			if err == nil {
				c.SetProxy(nil) // keep the test on loopback regardless of HTTP(S)_PROXY
			}
			return c, err
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = svc.RefreshToken(ctx, "rt-test", "")
	require.Error(t, err, "capture listener never completes the handshake")

	select {
	case h := <-got:
		require.Equal(t, []uint16{0x1301, 0x1302, 0x1303, 0xc02b, 0xc02f, 0xc02c, 0xc030, 0xcca9, 0xcca8, 0xc009, 0xc013, 0xc00a, 0xc014, 0x009c, 0x009d, 0x002f, 0x0035}, h.ciphers)
		require.Equal(t, []uint16{0x11ec, 0x001d, 0x0017, 0x0018}, h.groups)
		require.Equal(t, []string{"http/1.1"}, h.alpn)
	case <-time.After(5 * time.Second):
		t.Fatal("no ClientHello captured")
	}
}
