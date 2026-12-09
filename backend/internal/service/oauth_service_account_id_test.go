package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/oauth"
	"github.com/stretchr/testify/require"
)

// refreshContextRecorder is a ClaudeOAuthClient that records the context of the
// token calls it receives.
type refreshContextRecorder struct {
	ClaudeOAuthClient
	ctx context.Context
}

func (r *refreshContextRecorder) RefreshToken(ctx context.Context, _, _ string) (*oauth.TokenResponse, error) {
	r.ctx = ctx
	return &oauth.TokenResponse{AccessToken: "at", TokenType: "bearer", ExpiresIn: 28800}, nil
}

func TestRefreshAccountTokenRecordsAccountIDForTheOAuthClient(t *testing.T) {
	client := &refreshContextRecorder{}
	svc := NewOAuthService(nil, client)
	defer svc.Stop()

	_, err := svc.RefreshAccountToken(context.Background(), &Account{ID: 1201, Credentials: map[string]any{"refresh_token": "rt"}})
	require.NoError(t, err)
	id, ok := ClaudeOAuthAccountIDFromContext(client.ctx)
	require.True(t, ok)
	require.EqualValues(t, 1201, id)

	// A bare refresh is not tied to an account.
	_, err = svc.RefreshToken(context.Background(), "rt", "")
	require.NoError(t, err)
	_, ok = ClaudeOAuthAccountIDFromContext(client.ctx)
	require.False(t, ok)
}

func TestClaudeOAuthAccountIDContext(t *testing.T) {
	_, ok := ClaudeOAuthAccountIDFromContext(context.Background())
	require.False(t, ok)
	for _, id := range []int64{0, -1} {
		_, ok = ClaudeOAuthAccountIDFromContext(WithClaudeOAuthAccountID(context.Background(), id))
		require.False(t, ok, "non-positive ID %d must not be recorded", id)
	}
	id, ok := ClaudeOAuthAccountIDFromContext(WithClaudeOAuthAccountID(context.Background(), 1203))
	require.True(t, ok)
	require.EqualValues(t, 1203, id)
}
