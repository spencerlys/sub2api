package tlsfingerprint

// Expected fingerprint of the built-in default profile (nil / empty Profile),
// as computed from the ClientHello captured by dialer_local_test.go.
const (
	expectedDefaultJA4 = "t13d1714h1_5b57614c22b0_7baf387fc6ff"
	expectedDefaultJA3 = "44f88fca027f27bab4bb08d4af15f23e"
)

// Expected fingerprint of ClaudeCodeProfile(): the values observed from the real
// Claude Code 2.1.352 CLI (Bun 1.5/BoringSSL) against a local listener.
const (
	expectedClaudeCodeJA4 = "t13d1713h1_5b57614c22b0_cede769a2fb3"
	expectedClaudeCodeJA3 = "1523504b38f0fae0d881d4b6554aac1b"
)
