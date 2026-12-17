package repository

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// platformModelUnavailablePrefix keys one Redis hash per platform:
// field = upstream model name, value = unix seconds until which the model is
// treated as unavailable on the whole platform.
const platformModelUnavailablePrefix = "platform_model_unavailable:"

// platformModelUnavailableMarkScript records the model and keeps the hash alive
// at least as long as the newest entry. Fields expire logically (readers drop
// past entries); the key TTL bounds the hash's lifetime.
var platformModelUnavailableMarkScript = redis.NewScript(`
	redis.call('HSET', KEYS[1], ARGV[1], ARGV[2])
	local ttl = redis.call('TTL', KEYS[1])
	if ttl < tonumber(ARGV[3]) then
		redis.call('EXPIRE', KEYS[1], ARGV[3])
	end
	return 1
`)

func platformModelUnavailableKey(platform string) string {
	return platformModelUnavailablePrefix + strings.TrimSpace(platform)
}

// MarkPlatformModelUnavailable implements service.PlatformModelUnavailableStore.
func (c *tempUnschedCache) MarkPlatformModelUnavailable(ctx context.Context, platform, model string, until time.Time) error {
	ttlSeconds := int64(time.Until(until).Seconds()) + 1
	if ttlSeconds < 1 {
		return nil
	}
	return platformModelUnavailableMarkScript.Run(ctx, c.rdb,
		[]string{platformModelUnavailableKey(platform)},
		model, strconv.FormatInt(until.Unix(), 10), ttlSeconds,
	).Err()
}

// ListPlatformModelsUnavailable implements service.PlatformModelUnavailableStore.
// Expired entries are dropped from the result.
func (c *tempUnschedCache) ListPlatformModelsUnavailable(ctx context.Context, platform string) (map[string]time.Time, error) {
	raw, err := c.rdb.HGetAll(ctx, platformModelUnavailableKey(platform)).Result()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make(map[string]time.Time, len(raw))
	for model, value := range raw {
		unix, parseErr := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if parseErr != nil {
			continue
		}
		until := time.Unix(unix, 0)
		if until.After(now) {
			out[model] = until
		}
	}
	return out, nil
}
