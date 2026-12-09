package antigravity

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"reflect"
	"testing"
	"time"
)

// alpnCaptureConn replays bytes already buffered while reading the CONNECT line.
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
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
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

// The official client is a Go program that offers h2 then http/1.1. A proxy
// transport with a custom DialContext sends no ALPN at all unless HTTP/2 is
// forced, which is a visible difference on every proxied account.
func TestNewClient_ProxyOffersHTTP2(t *testing.T) {
	proxyURL, got := startALPNCaptureProxy(t)
	client, err := NewClient(proxyURL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	tr, ok := client.httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T, want *http.Transport", client.httpClient.Transport)
	}
	if !tr.ForceAttemptHTTP2 {
		t.Fatal("proxy transport must force HTTP/2")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := client.RefreshToken(ctx, "not-a-real-token"); err == nil {
		t.Fatal("the capture proxy never completes a handshake; an error is expected")
	}
	select {
	case protos := <-got:
		if want := []string{"h2", "http/1.1"}; !reflect.DeepEqual(protos, want) {
			t.Fatalf("ALPN offered = %v, want %v", protos, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no ClientHello reached the capture proxy")
	}
}
