package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestThinkingSignatureCache_MarkAndCount(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer func() { _ = client.Close() }()
	store := NewThinkingSignatureCache(client)
	ctx := context.Background()

	require.NoError(t, store.MarkIssued(ctx, []string{"aa", "bb"}, 30*24*time.Hour))
	require.True(t, server.Exists(thinkingSignatureKeyPrefix+"aa"))
	require.Equal(t, 30*24*time.Hour, server.TTL(thinkingSignatureKeyPrefix+"aa"))

	known, err := store.CountIssued(ctx, []string{"aa", "bb"})
	require.NoError(t, err)
	require.Equal(t, 2, known)

	known, err = store.CountIssued(ctx, []string{"aa", "cc"})
	require.NoError(t, err)
	require.Equal(t, 1, known)

	server.FastForward(31 * 24 * time.Hour)
	known, err = store.CountIssued(ctx, []string{"aa", "bb"})
	require.NoError(t, err)
	require.Zero(t, known, "entries expire after their TTL")
}

func TestThinkingSignatureCache_RedisDownReturnsError(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	defer func() { _ = client.Close() }()
	store := NewThinkingSignatureCache(client)
	server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := store.CountIssued(ctx, []string{"aa"})
	require.Error(t, err)
	require.Error(t, store.MarkIssued(ctx, []string{"aa"}, time.Hour))
}

func TestThinkingSignatureCache_NilClient(t *testing.T) {
	store := NewThinkingSignatureCache(nil)
	require.NoError(t, store.MarkIssued(context.Background(), []string{"aa"}, time.Hour))
	_, err := store.CountIssued(context.Background(), []string{"aa"})
	require.Error(t, err, "a missing redis client must make lookups fail open")
}
