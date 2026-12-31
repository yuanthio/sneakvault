package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// FencedCacheStore prevents a slow reader from caching data that was loaded
// before a concurrent invalidation.
type FencedCacheStore interface {
	CacheStore
	// SetIfGeneration stores value only while generationKey still equals generation.
	SetIfGeneration(ctx context.Context, generationKey, generation, key, value string, ttl time.Duration) (bool, error)
	// InvalidateGeneration replaces generationKey and deletes keys atomically.
	InvalidateGeneration(ctx context.Context, generationKey, generation string, ttl time.Duration, keys ...string) error
}

var _ FencedCacheStore = (*Client)(nil)

var setIfGenerationScript = redis.NewScript(`
local current = redis.call("GET", KEYS[1]) or ""
if current ~= ARGV[1] then
  return 0
end
redis.call("SET", KEYS[2], ARGV[2], "PX", ARGV[3])
return 1
`)

var invalidateGenerationScript = redis.NewScript(`
redis.call("SET", KEYS[1], ARGV[1], "PX", ARGV[2])
for i = 2, #KEYS do
  redis.call("DEL", KEYS[i])
end
return 1
`)

func (c *Client) SetIfGeneration(ctx context.Context, generationKey, generation, key, value string, ttl time.Duration) (bool, error) {
	stored, err := setIfGenerationScript.Run(ctx, c.rdb, []string{generationKey, key}, generation, value, ttlMillis(ttl)).Int64()
	if err != nil {
		return false, fmt.Errorf("redis fenced set: %w", err)
	}
	return stored == 1, nil
}

func (c *Client) InvalidateGeneration(ctx context.Context, generationKey, generation string, ttl time.Duration, keys ...string) error {
	all := append([]string{generationKey}, keys...)
	if err := invalidateGenerationScript.Run(ctx, c.rdb, all, generation, ttlMillis(ttl)).Err(); err != nil {
		return fmt.Errorf("redis fenced invalidate: %w", err)
	}
	return nil
}

func ttlMillis(ttl time.Duration) int64 {
	if ms := ttl.Milliseconds(); ms > 0 {
		return ms
	}
	return 1
}
