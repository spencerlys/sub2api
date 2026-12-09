package model

import "testing"

func TestTLSFingerprintProfileValidate_ALPN(t *testing.T) {
	cases := []struct {
		alpn    []string
		wantErr bool
	}{
		{nil, false},
		{[]string{"http/1.1"}, false},
		{[]string{"h2", "http/1.1"}, true},
		{[]string{"h2"}, true},
	}
	for _, tc := range cases {
		p := &TLSFingerprintProfile{Name: "p", ALPNProtocols: tc.alpn}
		if err := p.Validate(); (err != nil) != tc.wantErr {
			t.Fatalf("ALPN %v: err=%v, wantErr=%v", tc.alpn, err, tc.wantErr)
		}
	}
}
