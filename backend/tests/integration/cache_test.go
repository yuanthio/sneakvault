package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
)

// isolatedCache namespaces keys so tests never touch the running store's cache.
type isolatedCache struct {
	client *redis.Client
	prefix string
}

func openIsolatedCache(t *testing.T) *isolatedCache {
	t.Helper()
	host := envOr("REDIS_HOST", "")
	if host == "" {
		t.Skip("REDIS_HOST not set; skipping redis test")
	}
	port := envOr("REDIS_PORT", "6379")
	client, err := redis.New(context.Background(), config.RedisConfig{Host: host, Port: port, DB: 0, Addr: host + ":" + port})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	cache := &isolatedCache{client: client, prefix: "itest:" + uuid.NewString() + ":"}
	t.Cleanup(func() {
		defer func() { _ = client.Close() }()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		keys, err := client.Raw().Keys(ctx, cache.prefix+"*").Result()
		if err == nil {
			err = client.Delete(ctx, keys...)
		}
		if err != nil {
			t.Errorf("cleanup redis keys: %v", err)
		}
	})
	return cache
}

func (c *isolatedCache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, c.prefix+key)
}

func (c *isolatedCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.client.Set(ctx, c.prefix+key, value, ttl)
}

func (c *isolatedCache) Delete(ctx context.Context, keys ...string) error {
	return c.client.Delete(ctx, c.prefixed(keys)...)
}

func (c *isolatedCache) SetIfGeneration(ctx context.Context, generationKey, generation, key, value string, ttl time.Duration) (bool, error) {
	return c.client.SetIfGeneration(ctx, c.prefix+generationKey, generation, c.prefix+key, value, ttl)
}

func (c *isolatedCache) InvalidateGeneration(ctx context.Context, generationKey, generation string, ttl time.Duration, keys ...string) error {
	return c.client.InvalidateGeneration(ctx, c.prefix+generationKey, generation, ttl, c.prefixed(keys)...)
}

func (c *isolatedCache) prefixed(keys []string) []string {
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = c.prefix + key
	}
	return out
}

func TestFencedCacheRejectsStaleFill(t *testing.T) {
	cache := openIsolatedCache(t)
	ctx := context.Background()

	if stored, err := cache.SetIfGeneration(ctx, "gen", "", "key", "v1", time.Minute); err != nil || !stored {
		t.Fatalf("first fill stored=%v err=%v", stored, err)
	}
	if ttl := cache.client.Raw().TTL(ctx, cache.prefix+"key").Val(); ttl <= 0 {
		t.Fatalf("ttl=%s", ttl)
	}
	if err := cache.InvalidateGeneration(ctx, "gen", "g2", time.Minute, "key"); err != nil {
		t.Fatal(err)
	}
	if stored, err := cache.SetIfGeneration(ctx, "gen", "", "key", "stale", time.Minute); err != nil || stored {
		t.Fatalf("stale fill stored=%v err=%v", stored, err)
	}
	if _, err := cache.Get(ctx, "key"); err != redis.ErrCacheMiss {
		t.Fatalf("expected miss, got %v", err)
	}
	if stored, err := cache.SetIfGeneration(ctx, "gen", "g2", "key", "v2", time.Minute); err != nil || !stored {
		t.Fatalf("fresh fill stored=%v err=%v", stored, err)
	}
}
