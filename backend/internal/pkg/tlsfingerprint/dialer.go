// Package tlsfingerprint provides TLS fingerprint simulation for HTTP clients.
// It uses the utls library to create TLS connections whose ClientHello matches a
// configured client; the built-in default matches the Claude Code CLI native build.
package tlsfingerprint

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"time"

	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/proxy"
)

// Profile contains TLS fingerprint configuration.
// All slice fields use built-in defaults when empty.
type Profile struct {
	Name                string // Profile name for identification
	CipherSuites        []uint16
	Curves              []uint16
	PointFormats        []uint16
	EnableGREASE        bool
	SignatureAlgorithms []uint16 // Empty uses defaultSignatureAlgorithms
	ALPNProtocols       []string // Empty uses ["http/1.1"]
	SupportedVersions   []uint16 // Empty uses [TLS1.3, TLS1.2]
	KeyShareGroups      []uint16 // Empty uses [X25519]
	PSKModes            []uint16 // Empty uses [psk_dhe_ke]
	Extensions          []uint16 // Extension type IDs in order; empty uses defaultExtensionOrder
}

// DialFunc establishes the underlying TCP connection (to the target or to the proxy).
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

const (
	// DefaultDialTimeout bounds TCP connection establishment when no base dialer is supplied.
	DefaultDialTimeout = 10 * time.Second
	// DefaultHandshakeTimeout bounds the proxy CONNECT exchange plus the TLS handshake.
	// http.Transport.TLSHandshakeTimeout does not apply to a custom DialTLSContext,
	// so the fingerprint dialers enforce their own limit.
	DefaultHandshakeTimeout = 10 * time.Second
)

// Option configures a fingerprint dialer.
type Option func(*dialOptions)

type dialOptions struct {
	baseDialer       DialFunc
	handshakeTimeout time.Duration
	rootCAs          *x509.CertPool // nil = system roots; only overridden by tests
}

// WithBaseDialer sets the TCP dialer used to reach the target (direct) or the proxy.
func WithBaseDialer(fn DialFunc) Option {
	return func(o *dialOptions) {
		if fn != nil {
			o.baseDialer = fn
		}
	}
}

// WithHandshakeTimeout overrides DefaultHandshakeTimeout (<= 0 keeps the default).
func WithHandshakeTimeout(d time.Duration) Option {
	return func(o *dialOptions) {
		if d > 0 {
			o.handshakeTimeout = d
		}
	}
}

// withRootCAs lets package tests trust a local test certificate. Certificate
// verification itself is never disabled.
func withRootCAs(pool *x509.CertPool) Option {
	return func(o *dialOptions) { o.rootCAs = pool }
}

func newDialOptions(opts []Option) dialOptions {
	o := dialOptions{
		baseDialer:       (&net.Dialer{Timeout: DefaultDialTimeout}).DialContext,
		handshakeTimeout: DefaultHandshakeTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

// Dialer creates TLS connections with custom fingerprints.
type Dialer struct {
	profile *Profile
	opts    dialOptions
}

// HTTPProxyDialer creates TLS connections through HTTP/HTTPS proxies with custom fingerprints.
// It handles the CONNECT tunnel establishment before performing TLS handshake.
type HTTPProxyDialer struct {
	profile  *Profile
	proxyURL *url.URL
	opts     dialOptions
}

// SOCKS5ProxyDialer creates TLS connections through SOCKS5 proxies with custom fingerprints.
// It uses golang.org/x/net/proxy to establish the SOCKS5 tunnel.
type SOCKS5ProxyDialer struct {
	profile  *Profile
	proxyURL *url.URL
	opts     dialOptions
}

// Default TLS fingerprint values: the Claude Code CLI native build, which runs on
// Bun (BoringSSL), not Node.js/OpenSSL. Captured from Claude Code 2.1.337
// (macOS arm64) with a local listener; the BoringSSL ClientHello does not depend
// on the OS. Its X-Stainless-Runtime-Version header reports Bun's Node-compat
// version, which is why older captures were labelled "Node.js 24.x".
//
// JA3 Hash: 1523504b38f0fae0d881d4b6554aac1b
// JA4:      t13d1713h1_5b57614c22b0_7f527383e249
//
// Previous default (older Bun, with GREASE-ECH and no post-quantum key share):
// JA3 44f88fca027f27bab4bb08d4af15f23e / JA4 t13d1714h1_5b57614c22b0_7baf387fc6ff.
// To refresh: capture the current CLI's ClientHello against a local TLS listener
// (see dialer_local_test.go for the JA3/JA4 computation) and update these values
// together with expected_fingerprint_test.go.
var (
	// defaultCipherSuites contains the 17 cipher suites of the Claude Code (Bun) ClientHello
	// Order is critical for JA3 fingerprint matching
	defaultCipherSuites = []uint16{
		// TLS 1.3 cipher suites
		0x1301, // TLS_AES_128_GCM_SHA256
		0x1302, // TLS_AES_256_GCM_SHA384
		0x1303, // TLS_CHACHA20_POLY1305_SHA256

		// ECDHE + AES-GCM
		0xc02b, // TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256
		0xc02f, // TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256
		0xc02c, // TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384
		0xc030, // TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384

		// ECDHE + ChaCha20-Poly1305
		0xcca9, // TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256
		0xcca8, // TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256

		// ECDHE + AES-CBC-SHA (legacy fallback)
		0xc009, // TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA
		0xc013, // TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA
		0xc00a, // TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA
		0xc014, // TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA

		// RSA + AES-GCM (non-PFS)
		0x009c, // TLS_RSA_WITH_AES_128_GCM_SHA256
		0x009d, // TLS_RSA_WITH_AES_256_GCM_SHA384

		// RSA + AES-CBC-SHA (non-PFS, legacy)
		0x002f, // TLS_RSA_WITH_AES_128_CBC_SHA
		0x0035, // TLS_RSA_WITH_AES_256_CBC_SHA
	}

	// defaultCurves contains the 4 supported groups (post-quantum hybrid first)
	defaultCurves = []utls.CurveID{
		utls.X25519MLKEM768, // 0x11ec
		utls.X25519,         // 0x001d
		utls.CurveP256,      // 0x0017 (secp256r1)
		utls.CurveP384,      // 0x0018 (secp384r1)
	}

	// defaultKeyShareGroups are the key shares sent in the ClientHello
	defaultKeyShareGroups = []utls.CurveID{
		utls.X25519MLKEM768,
		utls.X25519,
	}

	// defaultPointFormats contains the point formats
	defaultPointFormats = []uint16{
		0, // uncompressed
	}

	// defaultSignatureAlgorithms contains the 11 signature algorithms
	defaultSignatureAlgorithms = []utls.SignatureScheme{
		0x0403, // ecdsa_secp256r1_sha256
		0x0804, // rsa_pss_rsae_sha256
		0x0401, // rsa_pkcs1_sha256
		0x0503, // ecdsa_secp384r1_sha384
		0x0805, // rsa_pss_rsae_sha384
		0x0501, // rsa_pkcs1_sha384
		0x0806, // rsa_pss_rsae_sha512
		0x0601, // rsa_pkcs1_sha512
		0x0807, // ed25519
		0x0603, // ecdsa_secp521r1_sha512
		0x0201, // rsa_pkcs1_sha1
	}
)

// NewDialer creates a new TLS fingerprint dialer.
// baseDialer is used for TCP connection establishment; nil uses a net.Dialer
// with DefaultDialTimeout. A non-nil baseDialer overrides WithBaseDialer.
func NewDialer(profile *Profile, baseDialer func(ctx context.Context, network, addr string) (net.Conn, error), opts ...Option) *Dialer {
	o := newDialOptions(opts)
	if baseDialer != nil {
		o.baseDialer = baseDialer
	}
	return &Dialer{profile: profile, opts: o}
}

// NewHTTPProxyDialer creates a new TLS fingerprint dialer that works through HTTP/HTTPS proxies.
// It establishes a CONNECT tunnel before performing TLS handshake with custom fingerprint.
// For https:// proxies the hop to the proxy is itself TLS (standard crypto/tls; the
// upstream only ever sees the inner, fingerprinted ClientHello).
func NewHTTPProxyDialer(profile *Profile, proxyURL *url.URL, opts ...Option) *HTTPProxyDialer {
	return &HTTPProxyDialer{profile: profile, proxyURL: proxyURL, opts: newDialOptions(opts)}
}

// NewSOCKS5ProxyDialer creates a new TLS fingerprint dialer that works through SOCKS5 proxies.
// It establishes a SOCKS5 tunnel before performing TLS handshake with custom fingerprint.
func NewSOCKS5ProxyDialer(profile *Profile, proxyURL *url.URL, opts ...Option) *SOCKS5ProxyDialer {
	return &SOCKS5ProxyDialer{profile: profile, proxyURL: proxyURL, opts: newDialOptions(opts)}
}

// contextDialer adapts a DialFunc to the golang.org/x/net/proxy dialer interfaces.
type contextDialer struct{ dial DialFunc }

func (d contextDialer) Dial(network, addr string) (net.Conn, error) {
	return d.dial(context.Background(), network, addr)
}

func (d contextDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	return d.dial(ctx, network, addr)
}

// withHandshakeDeadline returns a context bounded by the handshake timeout.
func (o dialOptions) withHandshakeDeadline(ctx context.Context) (context.Context, context.CancelFunc) {
	if o.handshakeTimeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, o.handshakeTimeout)
}

// DialTLSContext establishes a TLS connection through SOCKS5 proxy with the configured fingerprint.
// Flow: SOCKS5 CONNECT to target -> TLS handshake with utls on the tunnel
func (d *SOCKS5ProxyDialer) DialTLSContext(ctx context.Context, network, addr string) (net.Conn, error) {
	slog.Debug("tls_fingerprint_socks5_connecting", "proxy", d.proxyURL.Host, "target", addr)

	// Step 1: Create SOCKS5 dialer
	var auth *proxy.Auth
	if d.proxyURL.User != nil {
		username := d.proxyURL.User.Username()
		password, _ := d.proxyURL.User.Password()
		auth = &proxy.Auth{
			User:     username,
			Password: password,
		}
	}

	// Determine proxy address
	proxyAddr := d.proxyURL.Host
	if d.proxyURL.Port() == "" {
		proxyAddr = net.JoinHostPort(d.proxyURL.Hostname(), "1080") // Default SOCKS5 port
	}

	socksDialer, err := proxy.SOCKS5("tcp", proxyAddr, auth, contextDialer{dial: d.opts.baseDialer})
	if err != nil {
		slog.Debug("tls_fingerprint_socks5_dialer_failed", "error", err)
		return nil, fmt.Errorf("create SOCKS5 dialer: %w", err)
	}
	ctxDialer, ok := socksDialer.(proxy.ContextDialer)
	if !ok {
		return nil, errors.New("SOCKS5 dialer does not support context")
	}

	hsCtx, cancel := d.opts.withHandshakeDeadline(ctx)
	defer cancel()

	// Step 2: Establish SOCKS5 tunnel to target (honours ctx: dial + SOCKS negotiation)
	slog.Debug("tls_fingerprint_socks5_establishing_tunnel", "target", addr)
	conn, err := ctxDialer.DialContext(hsCtx, "tcp", addr)
	if err != nil {
		slog.Debug("tls_fingerprint_socks5_connect_failed", "error", err)
		return nil, fmt.Errorf("SOCKS5 connect: %w", err)
	}
	slog.Debug("tls_fingerprint_socks5_tunnel_established")

	// Step 3: Perform TLS handshake on the tunnel with utls fingerprint
	return performTLSHandshake(hsCtx, conn, d.profile, addr, d.opts)
}

// DialTLSContext establishes a TLS connection through HTTP proxy with the configured fingerprint.
// Flow: TCP connect to proxy -> CONNECT tunnel -> TLS handshake with utls
func (d *HTTPProxyDialer) DialTLSContext(ctx context.Context, network, addr string) (net.Conn, error) {
	slog.Debug("tls_fingerprint_http_proxy_connecting", "proxy", d.proxyURL.Host, "target", addr)

	// Step 1: TCP connect to proxy server
	var proxyAddr string
	if d.proxyURL.Port() != "" {
		proxyAddr = d.proxyURL.Host
	} else {
		// Default ports
		if d.proxyURL.Scheme == "https" {
			proxyAddr = net.JoinHostPort(d.proxyURL.Hostname(), "443")
		} else {
			proxyAddr = net.JoinHostPort(d.proxyURL.Hostname(), "80")
		}
	}

	conn, err := d.opts.baseDialer(ctx, "tcp", proxyAddr)
	if err != nil {
		slog.Debug("tls_fingerprint_http_proxy_connect_failed", "error", err)
		return nil, fmt.Errorf("connect to proxy: %w", err)
	}
	slog.Debug("tls_fingerprint_http_proxy_connected", "proxy_addr", proxyAddr)

	hsCtx, cancel := d.opts.withHandshakeDeadline(ctx)
	defer cancel()

	// Bound the CONNECT exchange: without this a proxy that accepts the TCP
	// connection but never answers would block this goroutine indefinitely.
	stopInterrupt := context.AfterFunc(hsCtx, func() {
		_ = conn.SetDeadline(time.Unix(1, 0))
	})
	if deadline, ok := hsCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	if d.proxyURL.Scheme == "https" {
		// TLS to the proxy itself (standard verification against the proxy host).
		proxyTLS := tls.Client(conn, &tls.Config{
			ServerName: d.proxyURL.Hostname(),
			RootCAs:    d.opts.rootCAs,
			MinVersion: tls.VersionTLS12,
			NextProtos: []string{"http/1.1"},
		})
		if err := proxyTLS.HandshakeContext(hsCtx); err != nil {
			stopInterrupt()
			_ = conn.Close()
			return nil, fmt.Errorf("TLS handshake with proxy: %w", err)
		}
		conn = proxyTLS
	}

	// Step 2: Send CONNECT request to establish tunnel
	req := &http.Request{
		Method: "CONNECT",
		URL:    &url.URL{Opaque: addr},
		Host:   addr,
		Header: make(http.Header),
	}

	// Add proxy authentication if present
	if d.proxyURL.User != nil {
		username := d.proxyURL.User.Username()
		password, _ := d.proxyURL.User.Password()
		auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
		req.Header.Set("Proxy-Authorization", "Basic "+auth)
	}

	slog.Debug("tls_fingerprint_http_proxy_sending_connect", "target", addr)
	if err := req.Write(conn); err != nil {
		stopInterrupt()
		_ = conn.Close()
		slog.Debug("tls_fingerprint_http_proxy_write_failed", "error", err)
		return nil, connectError("write CONNECT request", hsCtx, err)
	}

	// Step 3: Read CONNECT response
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		stopInterrupt()
		_ = conn.Close()
		slog.Debug("tls_fingerprint_http_proxy_read_response_failed", "error", err)
		return nil, connectError("read CONNECT response", hsCtx, err)
	}
	// CONNECT response has no body; do not defer resp.Body.Close() as it wraps the
	// same conn that will be used for the TLS handshake.

	if resp.StatusCode != http.StatusOK {
		stopInterrupt()
		_ = conn.Close()
		slog.Debug("tls_fingerprint_http_proxy_connect_failed_status", "status_code", resp.StatusCode, "status", resp.Status)
		return nil, fmt.Errorf("proxy CONNECT failed: %s", resp.Status)
	}
	if br.Buffered() > 0 {
		// Bytes after the 200 would be lost (they sit in br, not conn) and corrupt the TLS stream.
		stopInterrupt()
		_ = conn.Close()
		return nil, errors.New("proxy sent unexpected data after CONNECT response")
	}
	if !stopInterrupt() {
		// The interrupt already fired (deadline/cancel raced the response).
		_ = conn.Close()
		return nil, connectError("CONNECT", hsCtx, context.Cause(hsCtx))
	}
	_ = conn.SetDeadline(time.Time{})
	slog.Debug("tls_fingerprint_http_proxy_tunnel_established")

	// Step 4: Perform TLS handshake on the tunnel with utls fingerprint
	return performTLSHandshake(hsCtx, conn, d.profile, addr, d.opts)
}

// connectError prefers the context error when the CONNECT exchange was interrupted.
func connectError(stage string, ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%s: %w", stage, ctxErr)
	}
	return fmt.Errorf("%s: %w", stage, err)
}

// DialTLSContext establishes a TLS connection with the configured fingerprint.
// This method is designed to be used as http.Transport.DialTLSContext.
func (d *Dialer) DialTLSContext(ctx context.Context, network, addr string) (net.Conn, error) {
	// Establish TCP connection using base dialer (supports proxy)
	slog.Debug("tls_fingerprint_dialing_tcp", "addr", addr)
	conn, err := d.opts.baseDialer(ctx, network, addr)
	if err != nil {
		slog.Debug("tls_fingerprint_tcp_dial_failed", "error", err)
		return nil, err
	}
	slog.Debug("tls_fingerprint_tcp_connected", "addr", addr)

	hsCtx, cancel := d.opts.withHandshakeDeadline(ctx)
	defer cancel()

	// Perform TLS handshake with utls fingerprint
	return performTLSHandshake(hsCtx, conn, d.profile, addr, d.opts)
}

// performTLSHandshake performs the uTLS handshake on an established connection.
// It builds a ClientHello spec from the profile, applies it, and completes the handshake.
// On failure, conn is closed and an error is returned. There is no fallback to the
// Go crypto/tls stack: a fingerprinted account either handshakes with its profile or fails.
//
// Certificate chain and hostname verification are always on (system roots; RootCAs is
// only replaced by package tests). The minimum negotiable version is TLS 1.2, matching
// Node.js/Bun/Go client defaults; it does not change the ClientHello bytes.
func performTLSHandshake(ctx context.Context, conn net.Conn, profile *Profile, addr string, opts dialOptions) (net.Conn, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}

	spec := buildClientHelloSpecFromProfile(profile)
	tlsConn := utls.UClient(conn, &utls.Config{ServerName: host, RootCAs: opts.rootCAs}, utls.HelloCustom)

	if err := tlsConn.ApplyPreset(spec); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("apply TLS preset: %w", err)
	}

	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("TLS handshake failed: %w", err)
	}

	state := tlsConn.ConnectionState()
	if p := state.NegotiatedProtocol; p != "" && p != "http/1.1" {
		// net/http only switches to HTTP/2 for *crypto/tls.Conn; on a uTLS conn it would
		// speak HTTP/1.1 into an h2 session. Fail loudly instead of corrupting requests.
		_ = tlsConn.Close()
		return nil, fmt.Errorf("TLS fingerprint: server negotiated ALPN %q but fingerprinted connections only support http/1.1 (remove h2 from the profile ALPN list)", p)
	}
	slog.Debug("tls_fingerprint_handshake_success",
		"host", host,
		"version", state.Version,
		"cipher_suite", state.CipherSuite,
		"alpn", state.NegotiatedProtocol)

	return tlsConn, nil
}

// toUTLSCurves converts uint16 slice to utls.CurveID slice.
func toUTLSCurves(curves []uint16) []utls.CurveID {
	result := make([]utls.CurveID, len(curves))
	for i, c := range curves {
		result[i] = utls.CurveID(c)
	}
	return result
}

// defaultExtensionOrder is the Claude Code (Bun/BoringSSL) extension order.
// Used when Profile.Extensions is empty.
var defaultExtensionOrder = []uint16{
	0,     // server_name
	23,    // extended_master_secret
	65281, // renegotiation_info
	10,    // supported_groups
	11,    // ec_point_formats
	35,    // session_ticket
	16,    // alpn
	5,     // status_request
	13,    // signature_algorithms
	18,    // signed_certificate_timestamp
	51,    // key_share
	45,    // psk_key_exchange_modes
	43,    // supported_versions
}

// isGREASEValue checks if a uint16 value matches the TLS GREASE pattern (0x?a?a).
func isGREASEValue(v uint16) bool {
	return v&0x0f0f == 0x0a0a && v>>8 == v&0xff
}

// buildClientHelloSpecFromProfile constructs ClientHelloSpec from a Profile.
// This is a standalone function that can be used by both Dialer and HTTPProxyDialer.
func buildClientHelloSpecFromProfile(profile *Profile) *utls.ClientHelloSpec {
	// Resolve effective values (profile overrides or built-in defaults)
	cipherSuites := defaultCipherSuites
	if profile != nil && len(profile.CipherSuites) > 0 {
		cipherSuites = profile.CipherSuites
	}

	curves := defaultCurves
	if profile != nil && len(profile.Curves) > 0 {
		curves = toUTLSCurves(profile.Curves)
	}

	pointFormats := defaultPointFormats
	if profile != nil && len(profile.PointFormats) > 0 {
		pointFormats = profile.PointFormats
	}

	signatureAlgorithms := defaultSignatureAlgorithms
	if profile != nil && len(profile.SignatureAlgorithms) > 0 {
		signatureAlgorithms = make([]utls.SignatureScheme, len(profile.SignatureAlgorithms))
		for i, s := range profile.SignatureAlgorithms {
			signatureAlgorithms[i] = utls.SignatureScheme(s)
		}
	}

	alpnProtocols := []string{"http/1.1"}
	if profile != nil && len(profile.ALPNProtocols) > 0 {
		alpnProtocols = profile.ALPNProtocols
	}

	supportedVersions := []uint16{utls.VersionTLS13, utls.VersionTLS12}
	if profile != nil && len(profile.SupportedVersions) > 0 {
		supportedVersions = profile.SupportedVersions
	}

	keyShareGroups := defaultKeyShareGroups
	if profile != nil && len(profile.KeyShareGroups) > 0 {
		keyShareGroups = toUTLSCurves(profile.KeyShareGroups)
	}

	pskModes := []uint16{uint16(utls.PskModeDHE)}
	if profile != nil && len(profile.PSKModes) > 0 {
		pskModes = profile.PSKModes
	}

	enableGREASE := profile != nil && profile.EnableGREASE

	// Build key shares
	keyShares := make([]utls.KeyShare, len(keyShareGroups))
	for i, g := range keyShareGroups {
		keyShares[i] = utls.KeyShare{Group: g}
	}

	// Determine extension order
	extOrder := defaultExtensionOrder
	if profile != nil && len(profile.Extensions) > 0 {
		extOrder = profile.Extensions
	}

	// Build extensions list from the ordered IDs.
	// Parametric extensions (curves, sigalgs, etc.) are populated with resolved profile values.
	// Unknown IDs use GenericExtension (sends type ID with empty data).
	extensions := make([]utls.TLSExtension, 0, len(extOrder)+2)
	for _, id := range extOrder {
		if isGREASEValue(id) {
			extensions = append(extensions, &utls.UtlsGREASEExtension{})
			continue
		}
		switch id {
		case 0: // server_name
			extensions = append(extensions, &utls.SNIExtension{})
		case 5: // status_request (OCSP)
			extensions = append(extensions, &utls.StatusRequestExtension{})
		case 10: // supported_groups
			extensions = append(extensions, &utls.SupportedCurvesExtension{Curves: curves})
		case 11: // ec_point_formats
			extensions = append(extensions, &utls.SupportedPointsExtension{SupportedPoints: toUint8s(pointFormats)})
		case 13: // signature_algorithms
			extensions = append(extensions, &utls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: signatureAlgorithms})
		case 16: // alpn
			extensions = append(extensions, &utls.ALPNExtension{AlpnProtocols: alpnProtocols})
		case 18: // signed_certificate_timestamp
			extensions = append(extensions, &utls.SCTExtension{})
		case 23: // extended_master_secret
			extensions = append(extensions, &utls.ExtendedMasterSecretExtension{})
		case 35: // session_ticket
			extensions = append(extensions, &utls.SessionTicketExtension{})
		case 43: // supported_versions
			extensions = append(extensions, &utls.SupportedVersionsExtension{Versions: supportedVersions})
		case 45: // psk_key_exchange_modes
			extensions = append(extensions, &utls.PSKKeyExchangeModesExtension{Modes: toUint8s(pskModes)})
		case 50: // signature_algorithms_cert
			extensions = append(extensions, &utls.SignatureAlgorithmsCertExtension{SupportedSignatureAlgorithms: signatureAlgorithms})
		case 51: // key_share
			extensions = append(extensions, &utls.KeyShareExtension{KeyShares: keyShares})
		case 0xfe0d: // encrypted_client_hello (ECH, 65037)
			// Send GREASE ECH with random payload — mimics Node.js behavior when no real ECHConfig is available.
			// An empty GenericExtension causes "error decoding message" from servers that validate ECH format.
			extensions = append(extensions, &utls.GREASEEncryptedClientHelloExtension{})
		case 0xff01: // renegotiation_info
			extensions = append(extensions, &utls.RenegotiationInfoExtension{})
		default:
			// Unknown extension — send as GenericExtension (type ID + empty data).
			// This covers encrypt_then_mac(22) and any future extensions.
			extensions = append(extensions, &utls.GenericExtension{Id: id})
		}
	}

	// For default extension order with EnableGREASE, wrap with GREASE bookends
	if enableGREASE && (profile == nil || len(profile.Extensions) == 0) {
		extensions = append([]utls.TLSExtension{&utls.UtlsGREASEExtension{}}, extensions...)
		extensions = append(extensions, &utls.UtlsGREASEExtension{})
	}

	return &utls.ClientHelloSpec{
		CipherSuites:       cipherSuites,
		CompressionMethods: []uint8{0}, // null compression only (standard)
		Extensions:         extensions,
		TLSVersMax:         utls.VersionTLS13,
		// Floor at TLS 1.2 (was 1.0). Only affects what the client accepts from the
		// server; supported_versions in the ClientHello is driven by the extension.
		TLSVersMin: utls.VersionTLS12,
	}
}

// toUint8s converts []uint16 to []uint8 (for utls fields that require []uint8).
func toUint8s(vals []uint16) []uint8 {
	out := make([]uint8, len(vals))
	for i, v := range vals {
		out[i] = uint8(v)
	}
	return out
}

// ClientHandshake performs the fingerprinted TLS handshake on an already
// established connection (direct, or a tunnel opened by a proxy) and returns the
// TLS connection plus a crypto/tls view of its state. Its shape matches
// imroc/req's Transport.SetTLSHandshake hook. addr may be "host" or "host:port".
// Certificate verification and the http/1.1-only ALPN rule are the same as for
// the dialers.
func ClientHandshake(ctx context.Context, plainConn net.Conn, profile *Profile, addr string, opts ...Option) (net.Conn, *tls.ConnectionState, error) {
	o := newDialOptions(opts)
	hsCtx, cancel := o.withHandshakeDeadline(ctx)
	defer cancel()
	conn, err := performTLSHandshake(hsCtx, plainConn, profile, addr, o)
	if err != nil {
		return nil, nil, err
	}
	uconn, ok := conn.(*utls.UConn)
	if !ok {
		_ = conn.Close()
		return nil, nil, errors.New("tls fingerprint: unexpected connection type")
	}
	cs := uconn.ConnectionState()
	return uconn, &tls.ConnectionState{
		Version:                     cs.Version,
		HandshakeComplete:           cs.HandshakeComplete,
		DidResume:                   cs.DidResume,
		CipherSuite:                 cs.CipherSuite,
		NegotiatedProtocol:          cs.NegotiatedProtocol,
		NegotiatedProtocolIsMutual:  cs.NegotiatedProtocolIsMutual,
		ServerName:                  cs.ServerName,
		PeerCertificates:            cs.PeerCertificates,
		VerifiedChains:              cs.VerifiedChains,
		SignedCertificateTimestamps: cs.SignedCertificateTimestamps,
		OCSPResponse:                cs.OCSPResponse,
	}, nil
}
