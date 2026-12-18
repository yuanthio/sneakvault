package integration_test

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/rs/zerolog"

	catalogdto "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
)

const catalogCacheHitBudget = 50 * time.Millisecond

func TestCatalogCategoriesCacheHitUnder50ms(t *testing.T) {
	svc, cleanup := newCatalogServiceWithRedis(t)
	defer cleanup()
	ctx := context.Background()

	if _, err := svc.ListCategories(ctx); err != nil {
		t.Fatalf("warm categories: %v", err)
	}

	median := medianDuration(t, 7, func() error {
		_, err := svc.ListCategories(ctx)
		return err
	})
	if median > catalogCacheHitBudget {
		t.Fatalf("redis categories cache hit median %s, want < %s", median, catalogCacheHitBudget)
	}
}

func TestCatalogProductsFirstPageCacheHitUnder50ms(t *testing.T) {
	svc, cleanup := newCatalogServiceWithRedis(t)
	defer cleanup()
	ctx := context.Background()

	query := catalogdto.ListProductsQuery{Page: 1, PageSize: 20}
	if _, _, err := svc.ListProducts(ctx, query); err != nil {
		t.Fatalf("warm products: %v", err)
	}

	median := medianDuration(t, 7, func() error {
		_, _, err := svc.ListProducts(ctx, query)
		return err
	})
	if median > catalogCacheHitBudget {
		t.Fatalf("redis products cache hit median %s, want < %s", median, catalogCacheHitBudget)
	}
}

func medianDuration(t *testing.T, samples int, fn func() error) time.Duration {
	t.Helper()
	if samples < 1 {
		t.Fatal("samples must be >= 1")
	}
	durs := make([]time.Duration, 0, samples)
	for i := 0; i < samples; i++ {
		start := time.Now()
		if err := fn(); err != nil {
			t.Fatalf("sample %d: %v", i, err)
		}
		durs = append(durs, time.Since(start))
	}
	sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
	return durs[len(durs)/2]
}

func newCatalogServiceWithRedis(t *testing.T) (*catalogservice.CatalogService, func()) {
	t.Helper()
	host := envOr("REDIS_HOST", "")
	if host == "" {
		t.Skip("REDIS_HOST not set; skipping redis latency test")
	}

	ctx := context.Background()
	store, storeCleanup := openIntegrationStore(t)

	port := envOr("REDIS_PORT", "6379")
	rdb, err := redis.New(ctx, config.RedisConfig{
		Host: host,
		Port: port,
		DB:   0,
		Addr: host + ":" + port,
	})
	if err != nil {
		storeCleanup()
		t.Fatalf("redis: %v", err)
	}

	svc := catalogservice.NewCatalogService(
		catalogrepo.NewCatalogRepository(store),
		rdb,
		zerolog.Nop(),
	)
	return svc, func() {
		_ = rdb.Close()
		storeCleanup()
	}
}
