package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestPlatformModelUnavailableStore(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store, ok := NewTempUnschedCache(client).(service.PlatformModelUnavailableStore)
	require.True(t, ok, "the temp-unsched cache provides the platform model store")

	ctx := context.Background()
	empty, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, empty)

	until := time.Now().Add(7 * 24 * time.Hour)
	require.NoError(t, store.MarkPlatformModelUnavailable(ctx, service.PlatformAnthropic, "claude-sonnet-4-5-20250929", until))
	// An expired entry must not be reported.
	require.NoError(t, client.HSet(ctx, platformModelUnavailableKey(service.PlatformAnthropic), "claude-3-5-haiku-20241022", time.Now().Add(-time.Minute).Unix()).Err())

	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, until.Unix(), got["claude-sonnet-4-5-20250929"].Unix())

	ttl := server.TTL(platformModelUnavailableKey(service.PlatformAnthropic))
	require.Greater(t, ttl, 6*24*time.Hour, "the hash lives at least as long as its newest entry")

	other, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Empty(t, other, "entries are per platform")
}
