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

func newPlatformModelStore(t *testing.T) (service.PlatformModelUnavailableStore, *miniredis.Miniredis, *redis.Client) {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store, ok := NewTempUnschedCache(client).(service.PlatformModelUnavailableStore)
	require.True(t, ok, "the temp-unsched cache provides the platform model store")
	return store, server, client
}

const storeTestModel = "claude-sonnet-4-5-20250929"

func TestPlatformModelStore_MarksOnlyAfterDistinctAccounts(t *testing.T) {
	store, server, _ := newPlatformModelStore(t)
	ctx := context.Background()
	until := time.Now().Add(7 * 24 * time.Hour)

	for i, id := range []int64{11, 11, 12} {
		count, marked, err := store.RecordPlatformModelNotFound(ctx, service.PlatformAnthropic, storeTestModel, id, until, 3)
		require.NoError(t, err)
		require.False(t, marked, "record %d", i)
		require.Equal(t, map[int]int{0: 1, 1: 1, 2: 2}[i], count, "the same account counts once")
	}
	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got)

	count, marked, err := store.RecordPlatformModelNotFound(ctx, service.PlatformAnthropic, storeTestModel, 13, until, 3)
	require.NoError(t, err)
	require.True(t, marked)
	require.Equal(t, 3, count)
	got, err = store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Equal(t, until.Unix(), got[storeTestModel].Unix())
	require.Greater(t, server.TTL(platformModelUnavailableKey(service.PlatformAnthropic)), 6*24*time.Hour)

	other, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Empty(t, other, "entries are per platform")
}

func TestPlatformModelStore_ExpiredAccountRecordsDoNotCount(t *testing.T) {
	store, _, client := newPlatformModelStore(t)
	ctx := context.Background()
	key := platformModelNotFoundAccountsKey(service.PlatformAnthropic, storeTestModel)
	require.NoError(t, client.HSet(ctx, key, "21", time.Now().Add(-time.Minute).Unix(), "22", time.Now().Add(-time.Minute).Unix()).Err())

	count, marked, err := store.RecordPlatformModelNotFound(ctx, service.PlatformAnthropic, storeTestModel, 23, time.Now().Add(time.Hour), 3)
	require.NoError(t, err)
	require.False(t, marked)
	require.Equal(t, 1, count)
	require.Equal(t, int64(1), client.HLen(ctx, key).Val(), "expired records are pruned")
}

func TestPlatformModelStore_RecentSuccessBlocksMarkAndSuccessClears(t *testing.T) {
	store, server, client := newPlatformModelStore(t)
	ctx := context.Background()
	until := time.Now().Add(time.Hour)

	cleared, err := store.RecordPlatformModelServed(ctx, service.PlatformAnthropic, storeTestModel, 720*time.Hour)
	require.NoError(t, err)
	require.False(t, cleared)
	require.Greater(t, server.TTL(platformModelServedKey(service.PlatformAnthropic, storeTestModel)), 700*time.Hour)

	for _, id := range []int64{31, 32, 33, 34} {
		_, marked, err := store.RecordPlatformModelNotFound(ctx, service.PlatformAnthropic, storeTestModel, id, until, 3)
		require.NoError(t, err)
		require.False(t, marked, "a recent success blocks the platform-wide mark")
	}

	server.Del(platformModelServedKey(service.PlatformAnthropic, storeTestModel))
	_, marked, err := store.RecordPlatformModelNotFound(ctx, service.PlatformAnthropic, storeTestModel, 35, until, 3)
	require.NoError(t, err)
	require.True(t, marked)

	cleared, err = store.RecordPlatformModelServed(ctx, service.PlatformAnthropic, storeTestModel, 720*time.Hour)
	require.NoError(t, err)
	require.True(t, cleared)
	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got, "a success clears the platform-wide mark")
	require.Zero(t, client.Exists(ctx, platformModelNotFoundAccountsKey(service.PlatformAnthropic, storeTestModel)).Val(), "and the per-account 404 records")
}

func TestPlatformModelStore_ZeroLookbackRecordsNoSuccess(t *testing.T) {
	store, _, client := newPlatformModelStore(t)
	ctx := context.Background()
	_, err := store.RecordPlatformModelServed(ctx, service.PlatformAnthropic, storeTestModel, 0)
	require.NoError(t, err)
	require.Zero(t, client.Exists(ctx, platformModelServedKey(service.PlatformAnthropic, storeTestModel)).Val())
}
