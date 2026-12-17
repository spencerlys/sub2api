package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAPIKeyAuthSnapshotGroupExcludeInjectedPromptUsageRoundtrip(t *testing.T) {
	groupID := int64(52)
	apiKey := &APIKey{
		ID: 84, UserID: 40, GroupID: &groupID, Key: "sk-injected-usage-roundtrip", Status: StatusActive,
		User: &User{ID: 40, Status: StatusActive},
		Group: &Group{
			ID: groupID, Name: "injected-usage-roundtrip", Platform: PlatformAnthropic, Status: StatusActive,
			Hydrated: true, ExcludeInjectedPromptUsage: true,
		},
	}
	svc := &APIKeyService{}

	payload, err := json.Marshal(&APIKeyAuthCacheEntry{Snapshot: svc.snapshotFromAPIKey(context.Background(), apiKey)})
	require.NoError(t, err)
	require.Contains(t, string(payload), `"exclude_injected_prompt_usage":true`)
	var cached APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(payload, &cached))

	materialized, used, err := svc.applyAuthCacheEntry(apiKey.Key, &cached)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, materialized.Group)
	require.True(t, materialized.Group.ExcludeInjectedPromptUsage)
	require.Equal(t, apiKeyAuthSnapshotVersion, cached.Snapshot.Version)
}
