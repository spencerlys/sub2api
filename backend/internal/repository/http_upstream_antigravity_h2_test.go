package repository

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type alpnCaptureConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *alpnCaptureConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// startALPNCaptureProxy is a loopback HTTP proxy that answers CONNECT itself,
// records the ALPN protocols offered in the ClientHello and drops the
// connection. Nothing is forwarded.
func startALPNCaptureProxy(t *testing.T) (string, <-chan []string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	got := make(chan []string, 8)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer func() { _ = conn.Close() }()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				br := bufio.NewReader(conn)
				req, err := http.ReadRequest(br)
				if err != nil || req.Method != http.MethodConnect {
					return
				}
				if _, err := conn.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n")); err != nil {
					return
				}
				srv := tls.Server(&alpnCaptureConn{Conn: conn, r: br}, &tls.Config{
					GetConfigForClient: func(chi *tls.ClientHelloInfo) (*tls.Config, error) {
						got <- append([]string{}, chi.SupportedProtos...)
						return nil, errors.New("captured")
					},
				})
				_ = srv.Handshake()
			}(conn)
		}
	}()
	return "http://" + ln.Addr().String(), got
}

func offeredALPN(t *testing.T, profile service.HTTPUpstreamProfile) []string {
	t.Helper()
	proxyURL, got := startALPNCaptureProxy(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ctx = service.WithHTTPUpstreamProfile(ctx, profile)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://upstream.invalid/v1internal:generateContent", strings.NewReader("{}"))
	require.NoError(t, err)
	resp, err := NewHTTPUpstream(nil).Do(req, proxyURL, 1, 1)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.Error(t, err, "the capture proxy never completes a handshake")
	select {
	case protos := <-got:
		return protos
	case <-time.After(5 * time.Second):
		t.Fatal("no ClientHello reached the capture proxy")
		return nil
	}
}

// The official Antigravity client is a Go program that offers h2 then http/1.1.
// The shared default transport sets a custom DialContext, which makes net/http
// send no ALPN at all, so Antigravity requests need their own protocol mode.
func TestHTTPUpstream_AntigravityProfileOffersHTTP2(t *testing.T) {
	require.Equal(t, []string{"h2", "http/1.1"}, offeredALPN(t, service.HTTPUpstreamProfileAntigravity))
}

// Other platforms keep the default transport: this change must not alter what
// they send.
func TestHTTPUpstream_DefaultProfileHandshakeUnchanged(t *testing.T) {
	require.Empty(t, offeredALPN(t, service.HTTPUpstreamProfileDefault))
}

func TestResolveProtocolMode_Antigravity(t *testing.T) {
	s, ok := NewHTTPUpstream(nil).(*httpUpstreamService)
	require.True(t, ok)
	require.Equal(t, upstreamProtocolModeAntigravityH2, s.resolveProtocolMode(service.HTTPUpstreamProfileAntigravity, "direct", nil))
}

// Go's stock HTTP/2 settings, without the PING health check the long-stream
// mode adds: the aim is to look like a plain Go client.
func TestBuildUpstreamTransport_AntigravityH2(t *testing.T) {
	tr, err := buildUpstreamTransport(http2KeepAliveTestPoolSettings(), nil, upstreamProtocolModeAntigravityH2)
	require.NoError(t, err)
	require.True(t, tr.ForceAttemptHTTP2)
	require.Nil(t, tr.HTTP2, "no explicit HTTP/2 tuning for the Antigravity mode")
}

// startForwardingConnectProxy is a minimal loopback HTTP CONNECT proxy.
func startForwardingConnectProxy(t *testing.T) *url.URL {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			http.Error(w, "CONNECT only", http.StatusMethodNotAllowed)
			return
		}
		target, err := net.DialTimeout("tcp", r.Host, 5*time.Second)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			_ = target.Close()
			http.Error(w, "no hijack", http.StatusInternalServerError)
			return
		}
		client, _, err := hj.Hijack()
		if err != nil {
			_ = target.Close()
			return
		}
		_, _ = client.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
		go func() { _, _ = io.Copy(target, client); _ = target.Close() }()
		go func() { _, _ = io.Copy(client, target); _ = client.Close() }()
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	return u
}

// Production accounts all sit behind a proxy: HTTP/2 must work end to end
// through a CONNECT tunnel, not only be offered in the handshake.
func TestBuildUpstreamTransport_AntigravityH2_ThroughConnectProxy(t *testing.T) {
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Proto)
	}))
	upstream.EnableHTTP2 = true
	upstream.StartTLS()
	defer upstream.Close()

	tr, err := buildUpstreamTransport(http2KeepAliveTestPoolSettings(), startForwardingConnectProxy(t), upstreamProtocolModeAntigravityH2)
	require.NoError(t, err)
	defer tr.CloseIdleConnections()
	roots := x509.NewCertPool()
	roots.AddCert(upstream.Certificate())
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, upstream.URL, strings.NewReader("{}"))
	require.NoError(t, err)
	resp, err := tr.RoundTrip(req)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, 2, resp.ProtoMajor)
	require.Equal(t, "HTTP/2.0", string(body))
}
