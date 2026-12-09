package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
)

type profileRecordingUpstream struct {
	profiles []HTTPUpstreamProfile
}

func (u *profileRecordingUpstream) record(req *http.Request) (*http.Response, error) {
	u.profiles = append(u.profiles, HTTPUpstreamProfileFromContext(req.Context()))
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("{}"))}, nil
}

func (u *profileRecordingUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	return u.record(req)
}

func (u *profileRecordingUpstream) DoWithTLS(req *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.record(req)
}

// Every Antigravity upstream request goes through doAntigravityUpstreamWith, so
// marking the profile there puts all of them on the HTTP/2 transport.
func TestDoAntigravityUpstream_MarksAntigravityProfile(t *testing.T) {
	up := &profileRecordingUpstream{}
	svc := &AntigravityGatewayService{httpUpstream: up}
	account := &Account{ID: 7, Platform: PlatformAntigravity, Type: AccountTypeOAuth, Concurrency: 1}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://upstream.invalid/v1internal:generateContent", strings.NewReader("{}"))
	require.NoError(t, err)
	resp, err := svc.doAntigravityUpstream(req, "", account)
	require.NoError(t, err)
	_ = resp.Body.Close()

	// A profile chosen by the caller is left alone.
	req2, err := http.NewRequestWithContext(WithHTTPUpstreamProfile(context.Background(), HTTPUpstreamProfileLongStream),
		http.MethodPost, "https://upstream.invalid/v1internal:generateContent", strings.NewReader("{}"))
	require.NoError(t, err)
	resp, err = svc.doAntigravityUpstream(req2, "", account)
	require.NoError(t, err)
	_ = resp.Body.Close()

	require.Equal(t, []HTTPUpstreamProfile{HTTPUpstreamProfileAntigravity, HTTPUpstreamProfileLongStream}, up.profiles)
}
