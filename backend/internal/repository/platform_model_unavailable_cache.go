package repository

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Platform-wide "model does not exist" bookkeeping. All keys of one platform
// share the {platform} hash tag so the scripts below stay single-slot.
//
//	platform_model:{p}:unavailable        hash  model -> unix until (platform-wide mark)
//	platform_model:{p}:not_found:<model>  hash  account id -> unix until (one definitive 404 per account)
//	platform_model:{p}:served:<model>     string, TTL = success lookback

func platformModelUnavailableKey(platform string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:unavailable"
}

func platformModelNotFoundAccountsKey(platform, model string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:not_found:" + model
}

func platformModelServedKey(platform, model string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:served:" + model
}

// platformModelNotFoundScript records one account's definitive 404, counts the
// distinct accounts with a live record, and marks the model platform-wide only
// when that count reaches the threshold and the model was not served within
// the success lookback. Atomic, so a concurrent success cannot be overwritten
// by a stale mark.
//
// KEYS: 1 not_found hash, 2 served key, 3 unavailable hash
// ARGV: 1 account id, 2 until unix, 3 ttl seconds, 4 now unix, 5 min accounts, 6 model
// Returns {distinct accounts, marked (0/1), served recently (0/1)}.
var platformModelNotFoundScript = redis.NewScript(`
	redis.call('HSET', KEYS[1], ARGV[1], ARGV[2])
	local ttl = tonumber(ARGV[3])
	if redis.call('TTL', KEYS[1]) < ttl then
		redis.call('EXPIRE', KEYS[1], ttl)
	end
	local now = tonumber(ARGV[4])
	local entries = redis.call('HGETALL', KEYS[1])
	local live = 0
	for i = 1, #entries, 2 do
		local untilTs = tonumber(entries[i + 1])
		if untilTs and untilTs > now then
			live = live + 1
		else
			redis.call('HDEL', KEYS[1], entries[i])
		end
	end
	local served = redis.call('EXISTS', KEYS[2])
	if live < tonumber(ARGV[5]) or served == 1 then
		return {live, 0, served}
	end
	redis.call('HSET', KEYS[3], ARGV[6], ARGV[2])
	if redis.call('TTL', KEYS[3]) < ttl then
		redis.call('EXPIRE', KEYS[3], ttl)
	end
	return {live, 1, served}
`)

// platformModelServedScript records a success and clears any platform-wide
// mark and per-account 404 records for the model.
//
// KEYS: 1 served key, 2 unavailable hash, 3 not_found hash
// ARGV: 1 lookback seconds (0 = do not record), 2 model
var platformModelServedScript = redis.NewScript(`
	local lookback = tonumber(ARGV[1])
	if lookback > 0 then
		redis.call('SET', KEYS[1], '1', 'EX', lookback)
	end
	local cleared = redis.call('HDEL', KEYS[2], ARGV[2])
	redis.call('DEL', KEYS[3])
	return cleared
`)

// RecordPlatformModelNotFound implements service.PlatformModelUnavailableStore.
func (c *tempUnschedCache) RecordPlatformModelNotFound(ctx context.Context, platform, model string, accountID int64, until time.Time, minAccounts int) (int, bool, error) {
	ttlSeconds := int64(time.Until(until).Seconds()) + 1
	if ttlSeconds < 1 {
		return 0, false, nil
	}
	if minAccounts < 1 {
		minAccounts = 1
	}
	res, err := platformModelNotFoundScript.Run(ctx, c.rdb,
		[]string{platformModelNotFoundAccountsKey(platform, model), platformModelServedKey(platform, model), platformModelUnavailableKey(platform)},
		strconv.FormatInt(accountID, 10), strconv.FormatInt(until.Unix(), 10), ttlSeconds, time.Now().Unix(), minAccounts, model,
	).Int64Slice()
	if err != nil {
		return 0, false, err
	}
	if len(res) < 2 {
		return 0, false, nil
	}
	return int(res[0]), res[1] == 1, nil
}

// RecordPlatformModelServed implements service.PlatformModelUnavailableStore.
// It reports whether a platform-wide mark was cleared.
func (c *tempUnschedCache) RecordPlatformModelServed(ctx context.Context, platform, model string, lookback time.Duration) (bool, error) {
	seconds := int64(lookback.Seconds())
	if seconds < 0 {
		seconds = 0
	}
	cleared, err := platformModelServedScript.Run(ctx, c.rdb,
		[]string{platformModelServedKey(platform, model), platformModelUnavailableKey(platform), platformModelNotFoundAccountsKey(platform, model)},
		seconds, model,
	).Int64()
	if err != nil {
		return false, err
	}
	return cleared > 0, nil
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
