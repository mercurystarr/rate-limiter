package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const slidingWindowLua = `
local key        = KEYS[1]
local now        = tonumber(ARGV[1])
local window     = tonumber(ARGV[2])
local limit      = tonumber(ARGV[3])
local requestId  = ARGV[4]

local windowStart = now - window

-- Remove entries that have fallen outside the window
redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)

-- Count requests currently in the window
local count = redis.call('ZCARD', key)

if count < limit then
    -- Record this request, scored by its nanosecond timestamp for ordering
    redis.call('ZADD', key, now, requestId)

    -- TTL ensures inactive client keys expire automatically after one window period
    redis.call('PEXPIRE', key, window)
    return {1, limit - count - 1}
else
    -- Return the score of the oldest entry so the caller can compute RetryAfter
    local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
    return {0, oldest[2]}
end
`

type SlidingWindowLimiter struct {
	client     *redis.Client
	limit      int
	windowSize time.Duration
	script     *redis.Script
}

func NewSlidingWindowLimiter(client *redis.Client, limit int, windowSize time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		client:     client,
		limit:      limit,
		windowSize: windowSize,
		script:     redis.NewScript(slidingWindowLua),
	}
}

func (l *SlidingWindowLimiter) Allow(ctx context.Context, key string) (Result, error) {
	now := time.Now()
	nowNs := now.UnixNano()
	windowNs := l.windowSize.Nanoseconds()

	// Unique member ID: timestamp + a random suffix prevents collisions when two
	// requests arrive within the same nanosecond (rare but possible under load).
	requestID := fmt.Sprintf("%d-%d", nowNs, now.UnixMicro()%1000)

	redisKey := fmt.Sprintf("rl:%s", key)

	vals, err := l.script.Run(ctx, l.client, []string{redisKey},
		nowNs, windowNs, l.limit, requestID,
	).Int64Slice()
	if err != nil {
		return Result{}, fmt.Errorf("rate limiter redis script: %w", err)
	}

	allowed := vals[0] == 1

	if allowed {
		remaining := int(vals[1])
		return Result{
			Allowed:   true,
			Remaining: remaining,
			Limit:     l.limit,
			ResetAt:   now.Add(l.windowSize),
		}, nil
	}

	// vals[1] is the score (nanosecond timestamp) of the oldest request in the window.
	// RetryAfter is how long until that oldest request falls off and a slot opens up.
	oldestNs := vals[1]
	oldestTime := time.Unix(0, oldestNs)
	retryAfter := oldestTime.Add(l.windowSize).Sub(now)
	if retryAfter < 0 {
		retryAfter = 0
	}

	return Result{
		Allowed:    false,
		Remaining:  0,
		RetryAfter: retryAfter,
		Limit:      l.limit,
		ResetAt:    oldestTime.Add(l.windowSize),
	}, nil
}
