package proxyurl

import (
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "direct", raw: "", want: ""},
		{name: "blank", raw: "   ", want: ""},
		{name: "no credentials", raw: "http://proxy.example.com:8080", want: "http://proxy.example.com:8080"},
		{name: "user and password", raw: "http://alice:s3cret@proxy.example.com:8080", want: "http://xxxxx@proxy.example.com:8080"},
		{name: "username only", raw: "https://tok-abc123@proxy.example.com:443", want: "https://xxxxx@proxy.example.com:443"},
		{name: "escaped password", raw: "socks5h://alice:p%40ss%3Aword@10.0.0.1:1080", want: "socks5h://xxxxx@10.0.0.1:1080"},
		{name: "ipv6 host", raw: "socks5://alice:s3cret@[2001:db8::1]:1080", want: "socks5://xxxxx@[2001:db8::1]:1080"},
		{name: "path query and fragment dropped", raw: "http://alice:s3cret@proxy.example.com:8080/p?token=t0k#frag", want: "http://xxxxx@proxy.example.com:8080"},
		{name: "surrounding whitespace", raw: "  http://alice:s3cret@proxy.example.com:8080  ", want: "http://xxxxx@proxy.example.com:8080"},
		{name: "missing scheme", raw: "alice:s3cret@proxy.example.com:8080", want: unparseableProxyURL},
		{name: "not a URL", raw: "direct", want: unparseableProxyURL},
		{name: "parse error", raw: "http://alice:s3cret@proxy.example.com:bad port", want: unparseableProxyURL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Redact(tt.raw)
			if got != tt.want {
				t.Fatalf("Redact(%q) = %q, want %q", tt.raw, got, tt.want)
			}
			for _, secret := range []string{"alice", "s3cret", "tok-abc123", "p%40ss", "t0k"} {
				if strings.Contains(got, secret) {
					t.Fatalf("Redact(%q) = %q leaks %q", tt.raw, got, secret)
				}
			}
		})
	}
}
