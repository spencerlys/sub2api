package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// The gateway reads strict_thinking_signatures from the request context group,
// which is materialized from the auth cache snapshot; losing it there would
// silently turn strict mode off.
func TestAPIKeyAuthSnapshotGroupStrictThinkingSignaturesRoundtrip(t *testing.T) {
	groupID := int64(52)
	apiKey := &APIKey{
		ID: 84, UserID: 40, GroupID: &groupID, Key: "sk-strict-sig-roundtrip", Status: StatusActive,
		User: &User{ID: 40, Status: StatusActive},
		Group: &Group{
			ID: groupID, Name: "strict-sig", Platform: PlatformAnthropic, Status: StatusActive,
			Hydrated: true, StrictThinkingSignatures: true,
		},
	}
	svc := &APIKeyService{}

	payload, err := json.Marshal(&APIKeyAuthCacheEntry{Snapshot: svc.snapshotFromAPIKey(context.Background(), apiKey)})
	require.NoError(t, err)
	require.Contains(t, string(payload), `"strict_thinking_signatures":true`)
	var cached APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(payload, &cached))

	materialized, used, err := svc.applyAuthCacheEntry(apiKey.Key, &cached)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, materialized.Group)
	require.True(t, materialized.Group.StrictThinkingSignatures)
	require.Equal(t, apiKeyAuthSnapshotVersion, cached.Snapshot.Version)
}
