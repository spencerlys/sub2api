package tlsfingerprint

// Expected fingerprint of the built-in default profile (nil / empty Profile),
// as computed from the ClientHello captured by dialer_local_test.go.
const (
	expectedDefaultJA4 = "t13d1714h1_5b57614c22b0_7baf387fc6ff"
	expectedDefaultJA3 = "44f88fca027f27bab4bb08d4af15f23e"
)
