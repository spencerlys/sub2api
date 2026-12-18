package tlsfingerprint

// Local-only tests: every connection goes to a listener on 127.0.0.1 started by
// the test itself. They capture the raw ClientHello the dialers emit and compute
// JA3/JA4 from it, and exercise the fail-closed paths (certificate, version,
// ALPN, proxy timeouts) without touching the network.

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- ClientHello capture + JA3/JA4 ----------------------------------------

type capturedHello struct {
	legacyVersion uint16
	ciphers       []uint16
	extensions    []uint16
	curves        []uint16
	pointFormats  []uint8
	sigAlgs       []uint16
	alpn          []string
	versions      []uint16
	keyShares     []uint16
	sni           string
}

func isGREASE16(v uint16) bool { return v&0x0f0f == 0x0a0a && v>>8 == v&0xff }

func withoutGREASE(in []uint16) []uint16 {
	out := make([]uint16, 0, len(in))
	for _, v := range in {
		if !isGREASE16(v) {
			out = append(out, v)
		}
	}
	return out
}

func joinU16(vals []uint16, sep string) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(int(v))
	}
	return strings.Join(parts, sep)
}

func (h *capturedHello) ja3() (string, string) {
	pf := make([]uint16, len(h.pointFormats))
	for i, p := range h.pointFormats {
		pf[i] = uint16(p)
	}
	s := fmt.Sprintf("%d,%s,%s,%s,%s", h.legacyVersion,
		joinU16(withoutGREASE(h.ciphers), "-"),
		joinU16(withoutGREASE(h.extensions), "-"),
		joinU16(withoutGREASE(h.curves), "-"),
		joinU16(pf, "-"))
	sum := md5.Sum([]byte(s))
	return s, hex.EncodeToString(sum[:])
}

func (h *capturedHello) ja4() string {
	top := h.legacyVersion
	if vers := withoutGREASE(h.versions); len(vers) > 0 {
		top = 0
		for _, v := range vers {
			if v > top {
				top = v
			}
		}
	}
	verStr := map[uint16]string{0x0304: "13", 0x0303: "12", 0x0302: "11", 0x0301: "10"}[top]
	sniFlag := "i"
	if h.sni != "" {
		sniFlag = "d"
	}
	ciphers := withoutGREASE(h.ciphers)
	exts := withoutGREASE(h.extensions)
	alpn := "00"
	if len(h.alpn) > 0 && h.alpn[0] != "" {
		a := h.alpn[0]
		alpn = string(a[0]) + string(a[len(a)-1])
	}
	a := fmt.Sprintf("t%s%s%02d%02d%s", verStr, sniFlag, len(ciphers), len(exts), alpn)

	hexSorted := func(vals []uint16, skip map[uint16]bool) string {
		out := make([]string, 0, len(vals))
		for _, v := range vals {
			if !skip[v] {
				out = append(out, fmt.Sprintf("%04x", v))
			}
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	trunc := func(s string) string {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:])[:12]
	}
	b := trunc(hexSorted(ciphers, nil))
	cIn := hexSorted(exts, map[uint16]bool{0x0000: true, 0x0010: true})
	sigs := make([]string, 0, len(h.sigAlgs))
	for _, s := range withoutGREASE(h.sigAlgs) {
		sigs = append(sigs, fmt.Sprintf("%04x", s))
	}
	if len(sigs) > 0 {
		cIn += "_" + strings.Join(sigs, ",")
	}
	return a + "_" + b + "_" + trunc(cIn)
}

func u16s(b []byte) []uint16 {
	out := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		out = append(out, binary.BigEndian.Uint16(b[i:]))
	}
	return out
}

func parseClientHello(body []byte) (*capturedHello, error) {
	h := &capturedHello{}
	if len(body) < 38 {
		return nil, fmt.Errorf("short hello")
	}
	h.legacyVersion = binary.BigEndian.Uint16(body)
	p := 2 + 32
	p += 1 + int(body[p])
	cl := int(binary.BigEndian.Uint16(body[p:]))
	p += 2
	h.ciphers = u16s(body[p : p+cl])
	p += cl
	p += 1 + int(body[p])
	el := int(binary.BigEndian.Uint16(body[p:]))
	p += 2
	end := p + el
	for p+4 <= end {
		typ := binary.BigEndian.Uint16(body[p:])
		l := int(binary.BigEndian.Uint16(body[p+2:]))
		data := body[p+4 : p+4+l]
		p += 4 + l
		h.extensions = append(h.extensions, typ)
		switch typ {
		case 0:
			if len(data) > 5 {
				h.sni = string(data[5:])
			}
		case 10:
			h.curves = u16s(data[2:])
		case 11:
			h.pointFormats = append([]uint8(nil), data[1:]...)
		case 13:
			h.sigAlgs = u16s(data[2:])
		case 16:
			for i := 2; i < len(data); {
				n := int(data[i])
				h.alpn = append(h.alpn, string(data[i+1:i+1+n]))
				i += 1 + n
			}
		case 43:
			h.versions = u16s(data[1 : 1+int(data[0])])
		case 51:
			for i := 2; i+4 <= len(data); {
				h.keyShares = append(h.keyShares, binary.BigEndian.Uint16(data[i:]))
				i += 4 + int(binary.BigEndian.Uint16(data[i+2:]))
			}
		}
	}
	return h, nil
}

// readClientHello reads TLS records from conn until a full ClientHello handshake
// message is available (post-quantum key shares make it span several TCP reads).
func readClientHello(r io.Reader) (*capturedHello, error) {
	var hs []byte
	hdr := make([]byte, 5)
	for {
		if _, err := io.ReadFull(r, hdr); err != nil {
			return nil, err
		}
		if hdr[0] != 22 {
			return nil, fmt.Errorf("not a handshake record: %d", hdr[0])
		}
		rec := make([]byte, binary.BigEndian.Uint16(hdr[3:]))
		if _, err := io.ReadFull(r, rec); err != nil {
			return nil, err
		}
		hs = append(hs, rec...)
		if len(hs) >= 4 {
			n := int(hs[1])<<16 | int(hs[2])<<8 | int(hs[3])
			if len(hs) >= 4+n {
				if hs[0] != 1 {
					return nil, fmt.Errorf("not a ClientHello: %d", hs[0])
				}
				return parseClientHello(hs[4 : 4+n])
			}
		}
	}
}

// startHelloCapture accepts one connection, records its ClientHello and closes it.
func startHelloCapture(t *testing.T) (string, <-chan *capturedHello) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	ch := make(chan *capturedHello, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			close(ch)
			return
		}
		defer func() { _ = c.Close() }()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		h, err := readClientHello(c)
		if err != nil {
			close(ch)
			return
		}
		ch <- h
	}()
	return ln.Addr().String(), ch
}

// loopbackDialer resolves every target to the given loopback address so the
// dialer can use a hostname (and therefore send SNI) in tests.
func loopbackDialer(realAddr string) DialFunc {
	return func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, realAddr)
	}
}

func captureHello(t *testing.T, profile *Profile) *capturedHello {
	t.Helper()
	addr, ch := startHelloCapture(t)
	d := NewDialer(profile, loopbackDialer(addr), WithHandshakeTimeout(3*time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if conn, err := d.DialTLSContext(ctx, "tcp", "api.example.test:443"); err == nil {
		_ = conn.Close()
		t.Fatal("expected handshake to fail against the capture listener")
	}
	select {
	case h, ok := <-ch:
		if !ok || h == nil {
			t.Fatal("no ClientHello captured")
		}
		return h
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for ClientHello")
	}
	return nil
}

// ---- TLS test server helpers ------------------------------------------------

func newTestCert(t *testing.T, dnsNames ...string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: dnsNames[0]},
		DNSNames:              dnsNames,
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}

// startTLSServer completes handshakes with cfg and reports each result.
func startTLSServer(t *testing.T, cfg *tls.Config) (string, <-chan tls.ConnectionState) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	states := make(chan tls.ConnectionState, 4)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer func() { _ = c.Close() }()
				tc := tls.Server(c, cfg)
				_ = tc.SetDeadline(time.Now().Add(5 * time.Second))
				if err := tc.Handshake(); err == nil {
					states <- tc.ConnectionState()
					_, _ = io.Copy(io.Discard, tc)
				}
			}(c)
		}
	}()
	return ln.Addr().String(), states
}

func dialLocal(t *testing.T, profile *Profile, realAddr, target string, opts ...Option) (net.Conn, error) {
	t.Helper()
	opts = append([]Option{WithHandshakeTimeout(3 * time.Second)}, opts...)
	d := NewDialer(profile, loopbackDialer(realAddr), opts...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return d.DialTLSContext(ctx, "tcp", target)
}

// ---- Tests ------------------------------------------------------------------

func TestLocalCapture_DefaultProfileMatchesBuiltInSpec(t *testing.T) {
	h := captureHello(t, nil)
	if h.sni != "api.example.test" {
		t.Fatalf("SNI = %q, want api.example.test", h.sni)
	}
	if len(h.alpn) != 1 || h.alpn[0] != "http/1.1" {
		t.Fatalf("ALPN = %v, want [http/1.1]", h.alpn)
	}
	if got, want := withoutGREASE(h.ciphers), defaultCipherSuites; joinU16(got, ",") != joinU16(want, ",") {
		t.Fatalf("ciphers = %v, want %v", got, want)
	}
	if got := joinU16(h.extensions, ","); got != joinU16(defaultExtensionOrder, ",") {
		t.Fatalf("extension order = %s, want %s", got, joinU16(defaultExtensionOrder, ","))
	}
	if got := joinU16(h.versions, ","); got != "772,771" {
		t.Fatalf("supported_versions = %s, want 772,771 (TLS1.3, TLS1.2)", got)
	}
	_, ja3Hash := h.ja3()
	t.Logf("default profile JA3=%s JA4=%s", ja3Hash, h.ja4())
	if got := h.ja4(); got != expectedDefaultJA4 {
		t.Fatalf("JA4 = %s, want %s", got, expectedDefaultJA4)
	}
	if ja3Hash != expectedDefaultJA3 {
		t.Fatalf("JA3 = %s, want %s", ja3Hash, expectedDefaultJA3)
	}
}

func TestLocalCapture_ProfilesProduceDistinctHellos(t *testing.T) {
	custom := &Profile{
		Name:         "custom",
		CipherSuites: []uint16{0x1301, 0x1302, 0xc02f},
		Curves:       []uint16{29, 23},
		Extensions:   []uint16{0, 10, 11, 13, 16, 43, 45, 51},
	}
	a := captureHello(t, nil).ja4()
	b := captureHello(t, custom).ja4()
	if a == b {
		t.Fatalf("custom profile produced the default JA4 %s", a)
	}
}

func TestHandshake_VerifiesCertificateChainAndHostname(t *testing.T) {
	cert, pool := newTestCert(t, "api.example.test")
	addr, states := startTLSServer(t, &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"http/1.1"}})

	// Untrusted root: must fail (no InsecureSkipVerify anywhere on this path).
	if conn, err := dialLocal(t, nil, addr, "api.example.test:443"); err == nil {
		_ = conn.Close()
		t.Fatal("handshake with an untrusted certificate succeeded")
	} else if !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("unexpected error for untrusted cert: %v", err)
	}

	// Trusted root but wrong hostname: must fail.
	if conn, err := dialLocal(t, nil, addr, "other.example.test:443", withRootCAs(pool)); err == nil {
		_ = conn.Close()
		t.Fatal("handshake with a hostname mismatch succeeded")
	}

	// Trusted root and matching name: succeeds with TLS 1.3 and http/1.1.
	conn, err := dialLocal(t, nil, addr, "api.example.test:443", withRootCAs(pool))
	if err != nil {
		t.Fatalf("handshake with trusted cert failed: %v", err)
	}
	_ = conn.Close()
	select {
	case st := <-states:
		if st.Version != tls.VersionTLS13 {
			t.Fatalf("negotiated version %x, want TLS1.3", st.Version)
		}
		if st.ServerName != "api.example.test" {
			t.Fatalf("server saw SNI %q", st.ServerName)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not complete handshake")
	}
}

func TestSpec_MinimumVersionIsTLS12(t *testing.T) {
	// The ClientHello never offers < TLS 1.2 via supported_versions, but the
	// client-side acceptance floor (config.MinVersion) comes from TLSVersMin and
	// only matters against a server that ignores supported_versions. Keep it at
	// TLS 1.2 like Node.js, Bun and Go defaults, even if a profile lists 0x0302.
	for _, p := range []*Profile{nil, {Name: "legacy", SupportedVersions: []uint16{0x0304, 0x0303, 0x0302}}} {
		if got := buildClientHelloSpecFromProfile(p).TLSVersMin; got != 0x0303 {
			t.Fatalf("TLSVersMin = %#x, want TLS 1.2", got)
		}
	}
}

// Sanity check against a real TLS 1.1-only server (Go's server honours
// supported_versions, so this fails on version mismatch either way).
func TestHandshake_RefusesTLSBelow12(t *testing.T) {
	cert, pool := newTestCert(t, "api.example.test")
	addr, _ := startTLSServer(t, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS10,
		MaxVersion:   tls.VersionTLS11,
	})
	conn, err := dialLocal(t, nil, addr, "api.example.test:443", withRootCAs(pool))
	if err == nil {
		_ = conn.Close()
		t.Fatal("fingerprinted client accepted a TLS 1.1 server")
	}
}

func TestHandshake_FailsClosedWhenServerSelectsH2(t *testing.T) {
	cert, pool := newTestCert(t, "api.example.test")
	addr, _ := startTLSServer(t, &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"h2", "http/1.1"}})
	profile := &Profile{Name: "h2", ALPNProtocols: []string{"h2", "http/1.1"}}
	conn, err := dialLocal(t, profile, addr, "api.example.test:443", withRootCAs(pool))
	if err == nil {
		_ = conn.Close()
		t.Fatal("expected an error when the server negotiates h2 on a fingerprinted connection")
	}
	if !strings.Contains(err.Error(), "ALPN") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// startSilentListener accepts TCP connections and never writes anything.
func startSilentListener(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		for _, c := range conns {
			_ = c.Close()
		}
		mu.Unlock()
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
		}
	}()
	return ln.Addr().String()
}

func TestHTTPProxyDialer_CONNECTHonoursHandshakeTimeout(t *testing.T) {
	proxyAddr := startSilentListener(t)
	u, _ := url.Parse("http://" + proxyAddr)
	d := NewHTTPProxyDialer(nil, u, WithHandshakeTimeout(200*time.Millisecond))
	start := time.Now()
	conn, err := d.DialTLSContext(context.Background(), "tcp", "api.example.test:443")
	if err == nil {
		_ = conn.Close()
		t.Fatal("expected CONNECT to a silent proxy to fail")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("CONNECT to a silent proxy took %s; timeout not enforced", elapsed)
	}
}

func TestSOCKS5ProxyDialer_HonoursHandshakeTimeout(t *testing.T) {
	proxyAddr := startSilentListener(t)
	u, _ := url.Parse("socks5h://" + proxyAddr)
	d := NewSOCKS5ProxyDialer(nil, u, WithHandshakeTimeout(200*time.Millisecond))
	start := time.Now()
	conn, err := d.DialTLSContext(context.Background(), "tcp", "api.example.test:443")
	if err == nil {
		_ = conn.Close()
		t.Fatal("expected SOCKS5 negotiation with a silent proxy to fail")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("SOCKS5 to a silent proxy took %s; timeout not enforced", elapsed)
	}
}

// startConnectProxy runs a minimal CONNECT proxy. With tlsCert set it is an
// HTTPS proxy (TLS on the client->proxy hop). Every CONNECT is tunnelled to
// upstreamAddr regardless of the requested authority.
func startConnectProxy(t *testing.T, tlsCert *tls.Certificate, upstreamAddr string) (string, <-chan *http.Request) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	reqs := make(chan *http.Request, 4)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer func() { _ = c.Close() }()
				_ = c.SetDeadline(time.Now().Add(5 * time.Second))
				if tlsCert != nil {
					tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{*tlsCert}})
					if err := tc.Handshake(); err != nil {
						return
					}
					c = tc
				}
				br := bufio.NewReader(c)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				reqs <- req
				up, err := net.Dial("tcp", upstreamAddr)
				if err != nil {
					return
				}
				defer func() { _ = up.Close() }()
				_, _ = io.WriteString(c, "HTTP/1.1 200 Connection established\r\n\r\n")
				go func() { _, _ = io.Copy(up, br) }()
				_, _ = io.Copy(c, up)
			}(c)
		}
	}()
	return ln.Addr().String(), reqs
}

func TestHTTPSProxyDialer_TunnelsFingerprintedHello(t *testing.T) {
	proxyCert, proxyPool := newTestCert(t, "localhost")
	captureAddr, hellos := startHelloCapture(t)
	proxyAddr, reqs := startConnectProxy(t, &proxyCert, captureAddr)
	_, port, _ := net.SplitHostPort(proxyAddr)
	u, _ := url.Parse("https://user:secret@localhost:" + port)

	d := NewHTTPProxyDialer(nil, u, WithHandshakeTimeout(3*time.Second), withRootCAs(proxyPool))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if conn, err := d.DialTLSContext(ctx, "tcp", "api.example.test:443"); err == nil {
		_ = conn.Close()
	}

	select {
	case req := <-reqs:
		if req.Method != http.MethodConnect || req.Host != "api.example.test:443" {
			t.Fatalf("proxy saw %s %s", req.Method, req.Host)
		}
		if !strings.HasPrefix(req.Header.Get("Proxy-Authorization"), "Basic ") {
			t.Fatal("proxy credentials were not sent inside the TLS tunnel")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("HTTPS proxy never received a CONNECT (TLS to proxy failed?)")
	}
	select {
	case h, ok := <-hellos:
		if !ok || h == nil {
			t.Fatal("no ClientHello reached the upstream through the HTTPS proxy")
		}
		if got := h.ja4(); got != expectedDefaultJA4 {
			t.Fatalf("upstream saw JA4 %s through HTTPS proxy, want fingerprinted %s", got, expectedDefaultJA4)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for tunnelled ClientHello")
	}
}

func TestHTTPProxyDialer_TunnelsFingerprintedHello(t *testing.T) {
	captureAddr, hellos := startHelloCapture(t)
	proxyAddr, reqs := startConnectProxy(t, nil, captureAddr)
	u, _ := url.Parse("http://" + proxyAddr)
	d := NewHTTPProxyDialer(nil, u, WithHandshakeTimeout(3*time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if conn, err := d.DialTLSContext(ctx, "tcp", "api.example.test:443"); err == nil {
		_ = conn.Close()
	}
	select {
	case <-reqs:
	case <-time.After(5 * time.Second):
		t.Fatal("proxy never received CONNECT")
	}
	select {
	case h, ok := <-hellos:
		if !ok || h == nil || h.ja4() != expectedDefaultJA4 || h.sni != "api.example.test" {
			t.Fatalf("unexpected tunnelled hello: %+v", h)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for tunnelled ClientHello")
	}
}

// ---- Built-in ClientHellos, field by field --------------------------------

func helloFields(h *capturedHello) map[string]string {
	pf := make([]uint16, len(h.pointFormats))
	for i, p := range h.pointFormats {
		pf[i] = uint16(p)
	}
	return map[string]string{
		"ciphers":      joinU16(h.ciphers, ","),
		"extensions":   joinU16(h.extensions, ","),
		"curves":       joinU16(h.curves, ","),
		"keyShares":    joinU16(h.keyShares, ","),
		"sigAlgs":      joinU16(h.sigAlgs, ","),
		"versions":     joinU16(h.versions, ","),
		"pointFormats": joinU16(pf, ","),
		"alpn":         strings.Join(h.alpn, ","),
		"sni":          h.sni,
	}
}

func assertHelloFields(t *testing.T, h *capturedHello, want map[string]string) {
	t.Helper()
	got := helloFields(h)
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %s, want %s", k, got[k], w)
		}
	}
}

const builtinCipherSuites = "4865,4866,4867,49195,49199,49196,49200,52393,52392,49161,49171,49162,49172,156,157,47,53"

// The default (empty) profile is the ClientHello production sends today. A
// Profile that only carries a name, which is what ResolveTLSProfile returns for
// accounts without a bound profile, must produce exactly the same hello.
func TestLocalCapture_DefaultMatchesProductionHello(t *testing.T) {
	want := map[string]string{
		"ciphers":      builtinCipherSuites,
		"extensions":   "0,65037,23,65281,10,11,35,16,5,13,18,51,45,43",
		"curves":       "29,23,24",
		"keyShares":    "29",
		"sigAlgs":      "1027,2052,1025,1283,2053,1281,2054,1537,513",
		"versions":     "772,771",
		"pointFormats": "0",
		"alpn":         "http/1.1",
		"sni":          "api.example.test",
	}
	for _, p := range []*Profile{nil, {Name: "Built-in Default (Node.js 24.x)"}} {
		h := captureHello(t, p)
		assertHelloFields(t, h, want)
		if got := h.ja4(); got != expectedDefaultJA4 {
			t.Errorf("JA4 = %s, want %s", got, expectedDefaultJA4)
		}
		if _, ja3 := h.ja3(); ja3 != expectedDefaultJA3 {
			t.Errorf("JA3 = %s, want %s", ja3, expectedDefaultJA3)
		}
	}
}

// The real Claude Code 2.1.352 ClientHello as captured from the CLI binary;
// ClaudeCodeProfile must reproduce it field by field, not just by hash.
func TestLocalCapture_ClaudeCodeProfileMatchesCapturedHello(t *testing.T) {
	h := captureHello(t, ClaudeCodeProfile())
	assertHelloFields(t, h, map[string]string{
		"ciphers":      builtinCipherSuites,
		"extensions":   "0,23,65281,10,11,35,16,5,13,18,51,45,43",
		"curves":       "4588,29,23,24",
		"keyShares":    "4588,29",
		"sigAlgs":      "2309,2310,2308,1027,2052,1025,1283,2053,1281,2054,1537,2055,1539,513",
		"versions":     "772,771",
		"pointFormats": "0",
		"alpn":         "http/1.1",
		"sni":          "api.example.test",
	})
	_, ja3 := h.ja3()
	t.Logf("Claude Code profile JA3=%s JA4=%s", ja3, h.ja4())
	if got := h.ja4(); got != expectedClaudeCodeJA4 {
		t.Errorf("JA4 = %s, want %s", got, expectedClaudeCodeJA4)
	}
	if ja3 != expectedClaudeCodeJA3 {
		t.Errorf("JA3 = %s, want %s", ja3, expectedClaudeCodeJA3)
	}
}

func TestHandshake_BuiltinKeyShareNegotiation(t *testing.T) {
	cases := []struct {
		name    string
		profile *Profile
		want    tls.CurveID
	}{
		{"default", nil, tls.X25519},
		{"claude code", ClaudeCodeProfile(), tls.X25519MLKEM768},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cert, pool := newTestCert(t, "api.example.test")
			addr, states := startTLSServer(t, &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"http/1.1"}})
			conn, err := dialLocal(t, tc.profile, addr, "api.example.test:443", withRootCAs(pool))
			if err != nil {
				t.Fatalf("handshake failed: %v", err)
			}
			_ = conn.Close()
			select {
			case st := <-states:
				if st.CurveID != tc.want {
					t.Fatalf("server negotiated group %v, want %v", st.CurveID, tc.want)
				}
				if st.NegotiatedProtocol != "http/1.1" {
					t.Fatalf("ALPN %q, want http/1.1", st.NegotiatedProtocol)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("server did not complete handshake")
			}
		})
	}
}

func TestHTTPProxyDialer_TunnelsClaudeCodeHello(t *testing.T) {
	captureAddr, hellos := startHelloCapture(t)
	proxyAddr, reqs := startConnectProxy(t, nil, captureAddr)
	u, _ := url.Parse("http://" + proxyAddr)
	d := NewHTTPProxyDialer(ClaudeCodeProfile(), u, WithHandshakeTimeout(3*time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if conn, err := d.DialTLSContext(ctx, "tcp", "api.example.test:443"); err == nil {
		_ = conn.Close()
	}
	select {
	case <-reqs:
	case <-time.After(5 * time.Second):
		t.Fatal("proxy never received CONNECT")
	}
	select {
	case h, ok := <-hellos:
		if !ok || h == nil || h.ja4() != expectedClaudeCodeJA4 {
			t.Fatalf("unexpected tunnelled hello: %+v", h)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for tunnelled ClientHello")
	}
}

func TestClaudeCodeProfile_ReturnsIndependentCopies(t *testing.T) {
	a := ClaudeCodeProfile()
	a.Curves[0] = 0
	a.Extensions = a.Extensions[:1]
	b := ClaudeCodeProfile()
	if b.Curves[0] != 0x11ec || len(b.Extensions) != 13 {
		t.Fatalf("ClaudeCodeProfile shares state between calls: %+v", b)
	}
	if b.Name != ClaudeCodeProfileName {
		t.Fatalf("Name = %q, want %q", b.Name, ClaudeCodeProfileName)
	}
}
