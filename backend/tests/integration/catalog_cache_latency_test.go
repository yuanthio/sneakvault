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
)

const catalogCacheHitBudget = 50 * time.Millisecond

func TestCatalogCategoriesCacheHitUnder50ms(t *testing.T) {
	svc := newCatalogServiceWithRedis(t)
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
	svc := newCatalogServiceWithRedis(t)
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

func newCatalogServiceWithRedis(t *testing.T) *catalogservice.CatalogService {
	t.Helper()
	store := openIntegrationStore(t)
	return catalogservice.NewCatalogService(catalogrepo.NewCatalogRepository(store), openIsolatedCache(t), zerolog.Nop())
}
