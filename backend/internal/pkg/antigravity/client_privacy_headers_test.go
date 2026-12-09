package antigravity

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type captureHeadersTransport struct {
	seen []http.Header
}

func (t *captureHeadersTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.seen = append(t.seen, req.Header.Clone())
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{}`)),
		Request:    req,
	}, nil
}

// The official client is a Go program. The privacy calls must not claim a
// Node.js runtime next to the antigravity User-Agent and a Go TLS handshake;
// they carry the same headers as the other v1internal calls.
func TestPrivacyCalls_DoNotClaimNodeRuntime(t *testing.T) {
	transport := &captureHeadersTransport{}
	client := &Client{httpClient: &http.Client{Transport: transport}}

	if _, err := client.SetUserSettings(context.Background(), "token"); err != nil {
		t.Fatalf("SetUserSettings: %v", err)
	}
	if _, err := client.FetchUserInfo(context.Background(), "token", "project"); err != nil {
		t.Fatalf("FetchUserInfo: %v", err)
	}
	if len(transport.seen) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(transport.seen))
	}
	for i, h := range transport.seen {
		if v := h.Get("X-Goog-Api-Client"); v != "" {
			t.Errorf("request %d: X-Goog-Api-Client = %q, want none", i, v)
		}
		if ua := h.Get("User-Agent"); !strings.HasPrefix(ua, "antigravity/") {
			t.Errorf("request %d: User-Agent = %q, want antigravity/...", i, ua)
		}
		if h.Get("Authorization") != "Bearer token" {
			t.Errorf("request %d: missing bearer token", i)
		}
	}
}
