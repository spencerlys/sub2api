package tlsfingerprint

import "slices"

// ClaudeCodeProfileName names the built-in ClientHello captured from Claude Code
// 2.1.352. It sits next to the default one (empty Profile, see the default*
// values in dialer.go) so that it can be rolled out per account before it
// replaces the default.
const ClaudeCodeProfileName = "Built-in Claude Code 2.1.352"

// ClientHello of the Claude Code CLI native build 2.1.352 (macOS arm64, Bun 1.5.0,
// BoringSSL), captured with a local listener on 2026-12-19; the BoringSSL
// ClientHello does not depend on the OS. Compared with the default profile it
// sends X25519MLKEM768 first in supported_groups and key_share, adds ed25519 and
// ecdsa_secp521r1_sha512 to signature_algorithms and has no GREASE ECH. Since
// 2.1.352 (Bun 1.5) signature_algorithms starts with the three ML-DSA schemes;
// 2.1.337 sent the same hello without them (JA4 ..._7f527383e249).
//
// JA3 Hash: 1523504b38f0fae0d881d4b6554aac1b
// JA4:      t13d1713h1_5b57614c22b0_cede769a2fb3
//
// Every field is spelled out so that the capture stays frozen even if the
// default values change. The local tests (dialer_local_test.go) reproduce it
// field by field and by JA3/JA4.
var (
	claudeCodeCipherSuites = []uint16{
		0x1301, 0x1302, 0x1303, // TLS 1.3
		0xc02b, 0xc02f, 0xc02c, 0xc030, // ECDHE + AES-GCM
		0xcca9, 0xcca8, // ECDHE + ChaCha20-Poly1305
		0xc009, 0xc013, 0xc00a, 0xc014, // ECDHE + AES-CBC-SHA
		0x009c, 0x009d, // RSA + AES-GCM
		0x002f, 0x0035, // RSA + AES-CBC-SHA
	}

	claudeCodeCurves = []uint16{
		0x11ec, // X25519MLKEM768
		0x001d, // X25519
		0x0017, // secp256r1
		0x0018, // secp384r1
	}

	claudeCodeKeyShareGroups = []uint16{
		0x11ec, // X25519MLKEM768
		0x001d, // X25519
	}

	claudeCodeSignatureAlgorithms = []uint16{
		0x0905, // mldsa65
		0x0906, // mldsa87
		0x0904, // mldsa44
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

	claudeCodeExtensions = []uint16{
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
)

// ClaudeCodeProfile returns the Claude Code 2.1.352 ClientHello as a fully
// populated Profile. Each call returns a fresh copy, so callers may not affect
// one another.
func ClaudeCodeProfile() *Profile {
	return &Profile{
		Name:                ClaudeCodeProfileName,
		CipherSuites:        slices.Clone(claudeCodeCipherSuites),
		Curves:              slices.Clone(claudeCodeCurves),
		PointFormats:        []uint16{0}, // uncompressed
		EnableGREASE:        false,
		SignatureAlgorithms: slices.Clone(claudeCodeSignatureAlgorithms),
		ALPNProtocols:       []string{"http/1.1"},
		SupportedVersions:   []uint16{0x0304, 0x0303}, // TLS 1.3, TLS 1.2
		KeyShareGroups:      slices.Clone(claudeCodeKeyShareGroups),
		PSKModes:            []uint16{1}, // psk_dhe_ke
		Extensions:          slices.Clone(claudeCodeExtensions),
	}
}
