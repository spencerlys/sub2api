package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

// thinkingSignatureKeyPrefix namespaces issued thinking-signature hashes.
// One key per hash (value "1") so each entry expires on its own TTL.
const thinkingSignatureKeyPrefix = "thinksig:"

type thinkingSignatureCache struct {
	rdb *redis.Client
}

// NewThinkingSignatureCache returns the Redis-backed issued-signature store.
func NewThinkingSignatureCache(rdb *redis.Client) service.ThinkingSignatureStore {
	return &thinkingSignatureCache{rdb: rdb}
}

func (c *thinkingSignatureCache) MarkIssued(ctx context.Context, hashes []string, ttl time.Duration) error {
	if c == nil || c.rdb == nil || len(hashes) == 0 {
		return nil
	}
	pipe := c.rdb.Pipeline()
	for _, h := range hashes {
		if h == "" {
			continue
		}
		pipe.Set(ctx, thinkingSignatureKeyPrefix+h, "1", ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// CountIssued uses one EXISTS per key in a pipeline (not multi-key EXISTS) so it
// also works when keys hash to different cluster slots.
func (c *thinkingSignatureCache) CountIssued(ctx context.Context, hashes []string) (int, error) {
	if c == nil || c.rdb == nil {
		return 0, errNilThinkingSignatureRedis
	}
	if len(hashes) == 0 {
		return 0, nil
	}
	pipe := c.rdb.Pipeline()
	cmds := make([]*redis.IntCmd, 0, len(hashes))
	for _, h := range hashes {
		cmds = append(cmds, pipe.Exists(ctx, thinkingSignatureKeyPrefix+h))
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	known := 0
	for _, cmd := range cmds {
		if cmd.Val() > 0 {
			known++
		}
	}
	return known, nil
}

type thinkingSignatureCacheError string

func (e thinkingSignatureCacheError) Error() string { return string(e) }

const errNilThinkingSignatureRedis = thinkingSignatureCacheError("thinking signature store: redis client not configured")
