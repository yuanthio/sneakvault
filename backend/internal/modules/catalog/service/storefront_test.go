package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func boolPtr(v bool) *bool { return &v }

func assertKind(t *testing.T, err error, kind apperrors.Kind) {
	t.Helper()
	if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != kind {
		t.Fatalf("expected %s, got %v", kind, err)
	}
}

func newStorefrontServices(repo *memoryCatalogRepo) (*CatalogService, *AdminCatalogService, *memoryCache) {
	cache := newMemoryCache()
	catalog := NewCatalogService(repo, cache, zerolog.Nop())
	return catalog, NewAdminCatalogService(repo, catalog, nil, zerolog.Nop()), cache
}

func TestPublicAndAdminCategoryLists(t *testing.T) {
	repo := &memoryCatalogRepo{categories: []entity.Category{
		{ID: uuid.New(), Name: "Running", Slug: "running", IsStorefront: true},
		{ID: uuid.New(), Name: "Test", Slug: "test"},
	}}
	catalog, admin, _ := newStorefrontServices(repo)

	public, err := catalog.ListCategories(context.Background())
	if err != nil || len(public) != 1 || public[0].Slug != "running" {
		t.Fatalf("public categories=%+v err=%v", public, err)
	}
	all, err := admin.ListCategories(context.Background())
	if err != nil || len(all) != 2 || !all[0].IsStorefront || all[1].IsStorefront {
		t.Fatalf("admin categories=%+v err=%v", all, err)
	}
}

func TestAdminCreateCategoryStorefrontFlag(t *testing.T) {
	_, admin, _ := newStorefrontServices(&memoryCatalogRepo{})
	cases := []struct {
		flag *bool
		want bool
	}{{nil, true}, {boolPtr(true), true}, {boolPtr(false), false}}
	for _, tc := range cases {
		created, err := admin.CreateCategory(context.Background(), dto.UpsertCategoryRequest{Name: "Trail", IsStorefront: tc.flag})
		if err != nil || created.IsStorefront != tc.want {
			t.Fatalf("created=%+v want is_storefront=%v err=%v", created, tc.want, err)
		}
	}

	_, err := admin.CreateCategory(context.Background(), dto.UpsertCategoryRequest{Name: "bad\x00name"})
	assertKind(t, err, apperrors.KindValidation)
}

func TestAdminUpdateCategoryStorefrontFlag(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	repo := &memoryCatalogRepo{categories: []entity.Category{{ID: id, Name: "Trail", Slug: "trail", IsStorefront: true}}}
	catalog, admin, cache := newStorefrontServices(repo)

	steps := []struct {
		flag *bool
		want bool
	}{{boolPtr(false), false}, {nil, false}, {boolPtr(true), true}, {nil, true}}
	for _, step := range steps {
		if _, err := catalog.ListCategories(ctx); err != nil {
			t.Fatal(err)
		}
		if _, _, err := catalog.ListProducts(ctx, dto.ListProductsQuery{}); err != nil {
			t.Fatal(err)
		}
		updated, err := admin.UpdateCategory(ctx, id, dto.UpsertCategoryRequest{Name: "Trail", IsStorefront: step.flag})
		if err != nil || updated.IsStorefront != step.want {
			t.Fatalf("updated=%+v want is_storefront=%v err=%v", updated, step.want, err)
		}
		if len(cache.data) != 0 {
			t.Fatalf("cache not invalidated: %v", cache.data)
		}
		public, err := catalog.ListCategories(ctx)
		if err != nil || (len(public) == 1) != step.want {
			t.Fatalf("public categories=%+v want visible=%v err=%v", public, step.want, err)
		}
	}
}

func TestProductDetailRequiresStorefront(t *testing.T) {
	cases := []struct {
		active, storefront, visible bool
	}{{true, true, true}, {true, false, false}, {false, true, false}, {false, false, false}}
	for _, tc := range cases {
		id := uuid.New()
		repo := &memoryCatalogRepo{details: map[string]*entity.ProductDetail{"shoe": {
			Product:  entity.Product{ID: id, Slug: "shoe", IsActive: tc.active},
			Category: entity.Category{ID: uuid.New(), IsStorefront: tc.storefront},
		}}}
		catalog, admin, _ := newStorefrontServices(repo)

		_, err := catalog.GetProductBySlug(context.Background(), "shoe")
		if tc.visible && err != nil {
			t.Fatalf("visible product: %v", err)
		}
		if !tc.visible {
			assertKind(t, err, apperrors.KindNotFound)
		}
		if _, _, err := admin.GetProduct(context.Background(), id); err != nil {
			t.Fatalf("admin detail: %v", err)
		}
		sellable := contracts.SellableVariant{IsActive: tc.active, IsStorefront: tc.storefront}
		if sellable.IsPurchasable() != tc.visible {
			t.Fatalf("purchasable mismatch for %+v", tc)
		}
	}

	catalog, _, _ := newStorefrontServices(&memoryCatalogRepo{})
	_, err := catalog.GetProductBySlug(context.Background(), "bad\x00slug")
	assertKind(t, err, apperrors.KindNotFound)
}

func TestProductListsExposeSizeCounts(t *testing.T) {
	repo := &memoryCatalogRepo{products: []entity.ProductListItem{{
		ID: uuid.New(), TotalStock: 9, AvailableSizeCount: 3, LowStockSizeCount: 2,
	}}}
	catalog, admin, _ := newStorefrontServices(repo)

	// The second pass reads the cached page.
	for i := 0; i < 2; i++ {
		items, _, err := catalog.ListProducts(context.Background(), dto.ListProductsQuery{})
		if err != nil || len(items) != 1 {
			t.Fatalf("items=%+v err=%v", items, err)
		}
		if items[0].TotalStock != 9 || items[0].AvailableSizeCount != 3 || items[0].LowStockSizeCount != 2 {
			t.Fatalf("unexpected counts: %+v", items[0])
		}
	}
	items, _, err := admin.ListProducts(context.Background(), dto.AdminListProductsQuery{})
	if err != nil || len(items) != 1 || items[0].AvailableSizeCount != 3 || items[0].LowStockSizeCount != 2 {
		t.Fatalf("admin items=%+v err=%v", items, err)
	}
}

func TestAdminListProductsFilters(t *testing.T) {
	repo := &memoryCatalogRepo{}
	_, admin, _ := newStorefrontServices(repo)

	_, meta, err := admin.ListProducts(context.Background(), dto.AdminListProductsQuery{
		Page: 2, PageSize: 500, Search: "  runner ", Category: " running ", IsActive: boolPtr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	got := repo.adminQuery
	if got.Search != "runner" || got.Category != "running" || got.IsActive == nil || *got.IsActive {
		t.Fatalf("unexpected filters: %+v", got)
	}
	if got.Page != 2 || got.PageSize != 100 || meta.PageSize != 100 {
		t.Fatalf("unexpected pagination: %+v %+v", got, meta)
	}

	for _, query := range []dto.AdminListProductsQuery{
		{Search: strings.Repeat("a", maxSearchRunes+1)},
		{Search: "a\x00b"},
		{Category: "\xff"},
	} {
		_, _, err := admin.ListProducts(context.Background(), query)
		assertKind(t, err, apperrors.KindValidation)
	}
}

func TestPublicListProductsValidatesFilters(t *testing.T) {
	catalog, _, _ := newStorefrontServices(&memoryCatalogRepo{})
	if _, _, err := catalog.ListProducts(context.Background(), dto.ListProductsQuery{Search: strings.Repeat("é", maxSearchRunes)}); err != nil {
		t.Fatalf("max length search: %v", err)
	}
	for _, query := range []dto.ListProductsQuery{
		{Search: strings.Repeat("a", maxSearchRunes+1)},
		{Category: "a\x00"},
		{Size: "\xff"},
	} {
		_, _, err := catalog.ListProducts(context.Background(), query)
		assertKind(t, err, apperrors.KindValidation)
	}
}

func TestCacheIgnoresLegacyKeysAndStaleFills(t *testing.T) {
	ctx := context.Background()
	repo := &memoryCatalogRepo{categories: []entity.Category{{ID: uuid.New(), Slug: "running", IsStorefront: true}}}
	catalog, _, cache := newStorefrontServices(repo)

	cache.data["catalog:categories"] = `[{"slug":"race-cat-1234abcd"}]`
	cache.data["catalog:products:first-page:v2"] = `{"items":[{"slug":"legacy"}]}`
	if items, err := catalog.ListCategories(ctx); err != nil || len(items) != 1 || items[0].Slug != "running" {
		t.Fatalf("legacy categories served: %+v err=%v", items, err)
	}
	if items, _, err := catalog.ListProducts(ctx, dto.ListProductsQuery{}); err != nil || len(items) != 0 {
		t.Fatalf("legacy products served: %+v err=%v", items, err)
	}

	if err := catalog.InvalidateCatalogCache(ctx); err != nil {
		t.Fatal(err)
	}
	repo.onRead = func() { _ = catalog.InvalidateCatalogCache(ctx) }
	_, _ = catalog.ListCategories(ctx)
	_, _, _ = catalog.ListProducts(ctx, dto.ListProductsQuery{})
	if _, ok := cache.data[categoriesCacheKey]; ok {
		t.Fatal("stale categories were cached")
	}
	if _, ok := cache.data[productsFirstPageKey]; ok {
		t.Fatal("stale products were cached")
	}
}

func TestCacheFailuresDoNotBreakCatalog(t *testing.T) {
	repo := &memoryCatalogRepo{categories: []entity.Category{{ID: uuid.New(), Name: "A", Slug: "a", IsStorefront: true}}}
	catalog, admin, cache := newStorefrontServices(repo)

	cache.data[categoriesCacheKey] = "[]"
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := catalog.InvalidateCatalogCache(cancelled); err != nil || len(cache.data) != 0 {
		t.Fatalf("invalidation after cancel: %v data=%v", err, cache.data)
	}

	cache.getErr = errors.New("redis down")
	cache.invalidErr = errors.New("redis down")
	if items, err := catalog.ListCategories(context.Background()); err != nil || len(items) != 1 {
		t.Fatalf("fallback read: %+v err=%v", items, err)
	}
	if len(cache.data) != 0 {
		t.Fatal("cache must not be filled without a known generation")
	}
	if _, err := admin.UpdateCategory(context.Background(), repo.categories[0].ID, dto.UpsertCategoryRequest{Name: "A"}); err != nil {
		t.Fatalf("update with failing cache: %v", err)
	}
}
