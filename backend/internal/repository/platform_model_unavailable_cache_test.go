package repository

import (
	"context"
	"fmt"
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

func notFoundRecord(accountID int64, requestID string, until time.Time, minAccounts int) service.PlatformModelNotFoundRecord {
	return service.PlatformModelNotFoundRecord{
		Platform: service.PlatformAnthropic, Model: storeTestModel, AccountID: accountID, RequestID: requestID,
		Until: until, UnservedUntil: time.Now().Add(time.Hour), MinAccounts: minAccounts, MinRequests: 2,
	}
}

// markServedEver records a success and then drops the "served recently" key,
// leaving only "served at all" (a retired model served long ago).
func markServedEver(t *testing.T, store service.PlatformModelUnavailableStore, server *miniredis.Miniredis) {
	t.Helper()
	_, err := store.RecordPlatformModelServed(context.Background(), service.PlatformAnthropic, storeTestModel, time.Hour)
	require.NoError(t, err)
	server.Del(platformModelServedKey(service.PlatformAnthropic, storeTestModel))
}

func TestPlatformModelStore_MarksOnlyAfterDistinctAccounts(t *testing.T) {
	store, server, _ := newPlatformModelStore(t)
	markServedEver(t, store, server)
	ctx := context.Background()
	until := time.Now().Add(7 * 24 * time.Hour)

	for i, id := range []int64{11, 11, 12} {
		res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(id, fmt.Sprintf("req-%d", i), until, 3))
		require.NoError(t, err)
		require.False(t, res.Marked, "record %d", i)
		require.Equal(t, map[int]int{0: 1, 1: 1, 2: 2}[i], res.Accounts, "the same account counts once")
	}
	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got)

	res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(13, "req-3", until, 3))
	require.NoError(t, err)
	require.True(t, res.Marked)
	require.Equal(t, 3, res.Accounts)
	require.Equal(t, until.Unix(), res.Until.Unix(), "a model served before gets the full TTL")
	got, err = store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Equal(t, until.Unix(), got[storeTestModel].Unix())
	require.Greater(t, server.TTL(platformModelUnavailableKey(service.PlatformAnthropic)), 6*24*time.Hour)

	other, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformOpenAI)
	require.NoError(t, err)
	require.Empty(t, other, "entries are per platform")
}

// One client request failing over across many accounts never marks.
func TestPlatformModelStore_OneRequestNeverMarks(t *testing.T) {
	store, server, _ := newPlatformModelStore(t)
	markServedEver(t, store, server)
	ctx := context.Background()
	until := time.Now().Add(7 * 24 * time.Hour)
	for _, id := range []int64{41, 42, 43, 44} {
		res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(id, "same-request", until, 3))
		require.NoError(t, err)
		require.False(t, res.Marked)
		require.Equal(t, 1, res.Requests)
	}
	res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(41, "second-request", until, 3))
	require.NoError(t, err)
	require.True(t, res.Marked, "a second request reaching any of the accounts completes it")
	require.Equal(t, 2, res.Requests)
	require.Equal(t, 4, res.Accounts)
}

// A model never served is marked only for the unserved TTL, and the mark is
// gone once that passes.
func TestPlatformModelStore_UnservedMarkExpiresAtShortTTL(t *testing.T) {
	store, server, _ := newPlatformModelStore(t)
	ctx := context.Background()
	until := time.Now().Add(7 * 24 * time.Hour)
	var res service.PlatformModelNotFoundResult
	for i, id := range []int64{51, 52, 53} {
		var err error
		res, err = store.RecordPlatformModelNotFound(ctx, notFoundRecord(id, fmt.Sprintf("req-%d", i), until, 3))
		require.NoError(t, err)
	}
	require.True(t, res.Marked)
	require.WithinDuration(t, time.Now().Add(time.Hour), res.Until, 5*time.Second)
	key := platformModelUnavailableKey(service.PlatformAnthropic)
	require.LessOrEqual(t, server.TTL(key), time.Hour+2*time.Second)
	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(time.Hour), got[storeTestModel], 5*time.Second)

	server.FastForward(time.Hour + 2*time.Second)
	got, err = store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got, "the unserved mark expired after the short TTL")

	// A zero unserved deadline means such a model is never marked.
	rec := notFoundRecord(54, "req-9", until, 3)
	rec.UnservedUntil = time.Time{}
	res, err = store.RecordPlatformModelNotFound(ctx, rec)
	require.NoError(t, err)
	require.False(t, res.Marked)
}

func TestPlatformModelStore_LegacyRecordsCountAsOneRequest(t *testing.T) {
	store, server, client := newPlatformModelStore(t)
	markServedEver(t, store, server)
	ctx := context.Background()
	key := platformModelNotFoundAccountsKey(service.PlatformAnthropic, storeTestModel)
	future := time.Now().Add(time.Hour).Unix()
	require.NoError(t, client.HSet(ctx, key, "61", future, "62", future).Err())

	res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(63, "new-request", time.Now().Add(time.Hour), 3))
	require.NoError(t, err)
	require.Equal(t, 3, res.Accounts)
	require.Equal(t, 2, res.Requests)
	require.True(t, res.Marked)
}

func TestPlatformModelStore_ExpiredAccountRecordsDoNotCount(t *testing.T) {
	store, _, client := newPlatformModelStore(t)
	ctx := context.Background()
	key := platformModelNotFoundAccountsKey(service.PlatformAnthropic, storeTestModel)
	past := time.Now().Add(-time.Minute).Unix()
	require.NoError(t, client.HSet(ctx, key, "21", fmt.Sprintf("%d|a", past), "22", past).Err())

	res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(23, "b", time.Now().Add(time.Hour), 3))
	require.NoError(t, err)
	require.False(t, res.Marked)
	require.Equal(t, 1, res.Accounts)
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
	require.Greater(t, server.TTL(platformModelServedEverKey(service.PlatformAnthropic, storeTestModel)), 300*24*time.Hour)

	for i, id := range []int64{31, 32, 33, 34} {
		res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(id, fmt.Sprintf("req-%d", i), until, 3))
		require.NoError(t, err)
		require.False(t, res.Marked, "a recent success blocks the platform-wide mark")
	}

	server.Del(platformModelServedKey(service.PlatformAnthropic, storeTestModel))
	res, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(35, "req-5", until, 3))
	require.NoError(t, err)
	require.True(t, res.Marked)

	cleared, err = store.RecordPlatformModelServed(ctx, service.PlatformAnthropic, storeTestModel, 720*time.Hour)
	require.NoError(t, err)
	require.True(t, cleared)
	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got, "a success clears the platform-wide mark")
	require.Zero(t, client.Exists(ctx, platformModelNotFoundAccountsKey(service.PlatformAnthropic, storeTestModel)).Val(), "and the per-account 404 records")
}

func TestPlatformModelStore_ZeroLookbackRecordsNoRecentSuccess(t *testing.T) {
	store, _, client := newPlatformModelStore(t)
	ctx := context.Background()
	_, err := store.RecordPlatformModelServed(ctx, service.PlatformAnthropic, storeTestModel, 0)
	require.NoError(t, err)
	require.Zero(t, client.Exists(ctx, platformModelServedKey(service.PlatformAnthropic, storeTestModel)).Val())
	require.Equal(t, int64(1), client.Exists(ctx, platformModelServedEverKey(service.PlatformAnthropic, storeTestModel)).Val())
}

func TestPlatformModelStore_ClearRemovesMarkAndRecords(t *testing.T) {
	store, server, client := newPlatformModelStore(t)
	markServedEver(t, store, server)
	ctx := context.Background()
	until := time.Now().Add(time.Hour)
	for i, id := range []int64{71, 72, 73} {
		_, err := store.RecordPlatformModelNotFound(ctx, notFoundRecord(id, fmt.Sprintf("req-%d", i), until, 3))
		require.NoError(t, err)
	}
	cleared, err := store.ClearPlatformModelUnavailable(ctx, service.PlatformAnthropic, storeTestModel)
	require.NoError(t, err)
	require.True(t, cleared)
	got, err := store.ListPlatformModelsUnavailable(ctx, service.PlatformAnthropic)
	require.NoError(t, err)
	require.Empty(t, got)
	require.Zero(t, client.Exists(ctx, platformModelNotFoundAccountsKey(service.PlatformAnthropic, storeTestModel)).Val())
	cleared, err = store.ClearPlatformModelUnavailable(ctx, service.PlatformAnthropic, storeTestModel)
	require.NoError(t, err)
	require.False(t, cleared)
}
