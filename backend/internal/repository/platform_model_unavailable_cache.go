package repository

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

// Platform-wide "model does not exist" bookkeeping. All keys of one platform
// share the {platform} hash tag so the scripts below stay single-slot.
//
//	platform_model:{p}:unavailable          hash  model -> unix until (platform-wide mark)
//	platform_model:{p}:not_found:<model>    hash  account id -> "unix until|request id" (one definitive 404 per account)
//	platform_model:{p}:served:<model>       string, TTL = success lookback (served recently)
//	platform_model:{p}:served_ever:<model>  string, TTL = platformModelServedEverTTL (served at all)

// platformModelServedEverTTL is how long "this model was served at all" is
// remembered; a model without that record is marked only briefly.
const platformModelServedEverTTL = 365 * 24 * time.Hour

func platformModelUnavailableKey(platform string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:unavailable"
}

func platformModelNotFoundAccountsKey(platform, model string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:not_found:" + model
}

func platformModelServedKey(platform, model string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:served:" + model
}

func platformModelServedEverKey(platform, model string) string {
	return "platform_model:{" + strings.TrimSpace(platform) + "}:served_ever:" + model
}

// platformModelNotFoundScript records one account's definitive 404 with its
// client request id, counts the distinct accounts and distinct requests among
// the live records, and marks the model platform-wide only when both reach
// their thresholds and the model was not served within the success lookback.
// A model never served at all is marked only until the shorter unserved
// deadline (0 = not marked). Atomic, so a concurrent success cannot be
// overwritten by a stale mark. Records written before request ids were kept
// (plain "until") all count as one request.
//
// KEYS: 1 not_found hash, 2 served key, 3 unavailable hash, 4 served_ever key
// ARGV: 1 account id, 2 record value, 3 record ttl seconds, 4 now unix,
//
//	5 min accounts, 6 model, 7 min requests, 8 until unix, 9 unserved until unix
//
// Returns {distinct accounts, distinct requests, marked (0/1), mark until unix}.
var platformModelNotFoundScript = redis.NewScript(`
	redis.call('HSET', KEYS[1], ARGV[1], ARGV[2])
	local ttl = tonumber(ARGV[3])
	if redis.call('TTL', KEYS[1]) < ttl then
		redis.call('EXPIRE', KEYS[1], ttl)
	end
	local now = tonumber(ARGV[4])
	local entries = redis.call('HGETALL', KEYS[1])
	local live = 0
	local requests = 0
	local seen = {}
	for i = 1, #entries, 2 do
		local value = entries[i + 1]
		local sep = string.find(value, '|', 1, true)
		local untilTs, rid
		if sep then
			untilTs = tonumber(string.sub(value, 1, sep - 1))
			rid = string.sub(value, sep + 1)
		else
			untilTs = tonumber(value)
			rid = ''
		end
		if untilTs and untilTs > now then
			live = live + 1
			if not seen[rid] then
				seen[rid] = true
				requests = requests + 1
			end
		else
			redis.call('HDEL', KEYS[1], entries[i])
		end
	end
	if live < tonumber(ARGV[5]) or requests < tonumber(ARGV[7]) or redis.call('EXISTS', KEYS[2]) == 1 then
		return {live, requests, 0, 0}
	end
	local markUntil = tonumber(ARGV[8])
	if redis.call('EXISTS', KEYS[4]) == 0 then
		markUntil = tonumber(ARGV[9])
	end
	if markUntil <= now then
		return {live, requests, 0, 0}
	end
	redis.call('HSET', KEYS[3], ARGV[6], markUntil)
	local markTTL = markUntil - now + 1
	if redis.call('TTL', KEYS[3]) < markTTL then
		redis.call('EXPIRE', KEYS[3], markTTL)
	end
	return {live, requests, 1, markUntil}
`)

// platformModelServedScript records a success, remembers that the model was
// served at all, and clears any platform-wide mark and per-account 404
// records for the model.
//
// KEYS: 1 served key, 2 unavailable hash, 3 not_found hash, 4 served_ever key
// ARGV: 1 lookback seconds (0 = do not record), 2 model, 3 served_ever seconds
var platformModelServedScript = redis.NewScript(`
	local lookback = tonumber(ARGV[1])
	if lookback > 0 then
		redis.call('SET', KEYS[1], '1', 'EX', lookback)
	end
	redis.call('SET', KEYS[4], '1', 'EX', tonumber(ARGV[3]))
	local cleared = redis.call('HDEL', KEYS[2], ARGV[2])
	redis.call('DEL', KEYS[3])
	return cleared
`)

// RecordPlatformModelNotFound implements service.PlatformModelUnavailableStore.
func (c *tempUnschedCache) RecordPlatformModelNotFound(ctx context.Context, rec service.PlatformModelNotFoundRecord) (service.PlatformModelNotFoundResult, error) {
	ttlSeconds := int64(time.Until(rec.Until).Seconds()) + 1
	if ttlSeconds < 1 || strings.TrimSpace(rec.RequestID) == "" {
		return service.PlatformModelNotFoundResult{}, nil
	}
	minAccounts := max(rec.MinAccounts, 1)
	minRequests := max(rec.MinRequests, 1)
	var unservedUntil int64
	if !rec.UnservedUntil.IsZero() {
		unservedUntil = min(rec.UnservedUntil.Unix(), rec.Until.Unix())
	}
	until := strconv.FormatInt(rec.Until.Unix(), 10)
	res, err := platformModelNotFoundScript.Run(ctx, c.rdb,
		[]string{
			platformModelNotFoundAccountsKey(rec.Platform, rec.Model), platformModelServedKey(rec.Platform, rec.Model),
			platformModelUnavailableKey(rec.Platform), platformModelServedEverKey(rec.Platform, rec.Model),
		},
		strconv.FormatInt(rec.AccountID, 10), until+"|"+rec.RequestID, ttlSeconds, time.Now().Unix(),
		minAccounts, rec.Model, minRequests, until, unservedUntil,
	).Int64Slice()
	if err != nil {
		return service.PlatformModelNotFoundResult{}, err
	}
	if len(res) < 4 {
		return service.PlatformModelNotFoundResult{}, nil
	}
	out := service.PlatformModelNotFoundResult{Accounts: int(res[0]), Requests: int(res[1]), Marked: res[2] == 1}
	if out.Marked {
		out.Until = time.Unix(res[3], 0)
	}
	return out, nil
}

// RecordPlatformModelServed implements service.PlatformModelUnavailableStore.
// It reports whether a platform-wide mark was cleared.
func (c *tempUnschedCache) RecordPlatformModelServed(ctx context.Context, platform, model string, lookback time.Duration) (bool, error) {
	seconds := max(int64(lookback.Seconds()), 0)
	cleared, err := platformModelServedScript.Run(ctx, c.rdb,
		[]string{
			platformModelServedKey(platform, model), platformModelUnavailableKey(platform),
			platformModelNotFoundAccountsKey(platform, model), platformModelServedEverKey(platform, model),
		},
		seconds, model, int64(platformModelServedEverTTL.Seconds()),
	).Int64()
	if err != nil {
		return false, err
	}
	return cleared > 0, nil
}

// ClearPlatformModelUnavailable implements service.PlatformModelUnavailableStore.
// It removes the platform-wide mark and the per-account 404 records of model.
func (c *tempUnschedCache) ClearPlatformModelUnavailable(ctx context.Context, platform, model string) (bool, error) {
	pipe := c.rdb.TxPipeline()
	cleared := pipe.HDel(ctx, platformModelUnavailableKey(platform), model)
	pipe.Del(ctx, platformModelNotFoundAccountsKey(platform, model))
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}
	return cleared.Val() > 0, nil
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
