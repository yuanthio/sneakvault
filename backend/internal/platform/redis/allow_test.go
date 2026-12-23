package redis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

func TestAllowKeepsFixedWindowWhileRequestsContinue(t *testing.T) {
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		t.Skip("REDIS_HOST not set; skipping redis rate limit test")
	}
	port := os.Getenv("REDIS_PORT")
	if port == "" {
		port = "6379"
	}

	ctx := context.Background()
	client, err := New(ctx, config.RedisConfig{
		Host: host,
		Port: port,
		DB:   0,
		Addr: host + ":" + port,
	})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	key := "ratelimit:test:" + uuid.NewString()
	t.Cleanup(func() { _ = client.Delete(context.Background(), key) })

	window := 2 * time.Second
	allowed, err := client.Allow(ctx, key, 1, window)
	if err != nil || !allowed {
		t.Fatalf("first allow=%v err=%v", allowed, err)
	}
	allowed, err = client.Allow(ctx, key, 1, window)
	if err != nil || allowed {
		t.Fatalf("second allow=%v err=%v, want limited", allowed, err)
	}

	ttl, err := client.rdb.TTL(ctx, key).Result()
	if err != nil {
		t.Fatalf("ttl: %v", err)
	}
	if ttl <= 0 || ttl > window {
		t.Fatalf("ttl=%s, want a remaining fixed window", ttl)
	}

	time.Sleep(1100 * time.Millisecond)
	allowed, err = client.Allow(ctx, key, 1, window)
	if err != nil || allowed {
		t.Fatalf("limited request must not extend the window: allow=%v err=%v", allowed, err)
	}

	time.Sleep(1200 * time.Millisecond)
	allowed, err = client.Allow(ctx, key, 1, window)
	if err != nil || !allowed {
		t.Fatalf("window should reset after the original TTL: allow=%v err=%v", allowed, err)
	}
}
