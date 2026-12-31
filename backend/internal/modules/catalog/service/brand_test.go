package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func newBrandRepo() *memoryCatalogRepo {
	return &memoryCatalogRepo{products: []entity.ProductListItem{
		{ID: uuid.New(), Slug: "runner", Brand: "Vault"},
		{ID: uuid.New(), Slug: "court", Brand: "Court Co"},
	}}
}

func listSlugs(t *testing.T, catalog *CatalogService, query dto.ListProductsQuery) string {
	t.Helper()
	items, meta, err := catalog.ListProducts(context.Background(), query)
	if err != nil {
		t.Fatalf("list products %+v: %v", query, err)
	}
	if meta.TotalItems != int64(len(items)) {
		t.Fatalf("total=%d items=%d", meta.TotalItems, len(items))
	}
	slugs := make([]string, 0, len(items))
	for _, item := range items {
		slugs = append(slugs, item.Slug)
	}
	return strings.Join(slugs, ",")
}

func TestListProductsPassesSearchAndBrand(t *testing.T) {
	repo := newBrandRepo()
	catalog, _, cache := newStorefrontServices(repo)

	got := listSlugs(t, catalog, dto.ListProductsQuery{Search: "  VR-42 ", Brand: "\u00a0 Vault\t"})
	if got != "runner" || repo.query.Search != "VR-42" || repo.query.Brand != "Vault" {
		t.Fatalf("got=%q query=%+v", got, repo.query)
	}
	if len(cache.data) != 0 {
		t.Fatalf("search combined with brand must not be cached: %v", cache.data)
	}

	if got := listSlugs(t, catalog, dto.ListProductsQuery{Brand: "   "}); got != "runner,court" || repo.query.Brand != "" {
		t.Fatalf("blank brand got=%q query=%+v", got, repo.query)
	}
	listSlugs(t, catalog, dto.ListProductsQuery{Brand: strings.Repeat("é", entity.MaxBrandRunes)})
}

func TestListProductsRejectsInvalidSearchAndBrand(t *testing.T) {
	repo := newBrandRepo()
	catalog, _, _ := newStorefrontServices(repo)
	for _, query := range []dto.ListProductsQuery{
		{Search: strings.Repeat("a", maxSearchRunes+1)},
		{Search: "sku\x00"},
		{Search: "\xff"},
		{Brand: strings.Repeat("a", entity.MaxBrandRunes+1)},
		{Brand: "Va\x00ult"},
		{Brand: "\xff"},
	} {
		_, _, err := catalog.ListProducts(context.Background(), query)
		assertKind(t, err, apperrors.KindValidation)
	}
	if repo.reads != 0 {
		t.Fatalf("invalid filters reached the repository %d times", repo.reads)
	}

	repo.readErr = apperrors.Internal("failed to list products", errors.New("db down"))
	_, _, err := catalog.ListProducts(context.Background(), dto.ListProductsQuery{Brand: "Vault"})
	assertKind(t, err, apperrors.KindInternal)
}

func TestBrandFilterHasItsOwnCacheKey(t *testing.T) {
	repo := newBrandRepo()
	catalog, _, cache := newStorefrontServices(repo)

	cases := []struct{ brand, want string }{
		{"", "runner,court"},
		{"Vault", "runner"},
		{"Court Co", "court"},
	}
	for pass := 0; pass < 2; pass++ {
		for _, tc := range cases {
			if got := listSlugs(t, catalog, dto.ListProductsQuery{Brand: tc.brand}); got != tc.want {
				t.Fatalf("pass %d brand=%q got=%q want %q", pass, tc.brand, got, tc.want)
			}
		}
	}
	if repo.reads != len(cases) {
		t.Fatalf("reads=%d, second pass should hit the cache", repo.reads)
	}
	if _, ok := cache.data[brandPageKey("Vault")]; !ok {
		t.Fatal("brand page was not cached")
	}
	if strings.Contains(brandPageKey("Vault"), "Vault") {
		t.Fatal("cache key must not embed raw input")
	}
}

func TestBrandCacheSkipsUnknownSpellings(t *testing.T) {
	repo := newBrandRepo()
	catalog, _, cache := newStorefrontServices(repo)

	if got := listSlugs(t, catalog, dto.ListProductsQuery{Brand: "Unknown"}); got != "" {
		t.Fatalf("unknown brand got=%q", got)
	}
	if got := listSlugs(t, catalog, dto.ListProductsQuery{Brand: "vAuLt"}); got != "runner" {
		t.Fatalf("case variant got=%q", got)
	}
	if len(cache.data) != 0 {
		t.Fatalf("arbitrary spellings must not create cache keys: %v", cache.data)
	}
}

func TestBrandCacheInvalidation(t *testing.T) {
	ctx := context.Background()
	repo := newBrandRepo()
	catalog, _, cache := newStorefrontServices(repo)
	query := dto.ListProductsQuery{Brand: "Vault"}

	listSlugs(t, catalog, query)
	repo.products = nil
	if err := catalog.InvalidateCatalogCache(ctx); err != nil {
		t.Fatal(err)
	}
	if got := listSlugs(t, catalog, query); got != "" {
		t.Fatalf("stale brand page served: %q", got)
	}

	// Losing the generation key must not revive an old entry.
	cache.generation = ""
	if got := listSlugs(t, catalog, query); got != "" {
		t.Fatalf("stale brand page revived: %q", got)
	}
}

func TestBrandCacheRejectsStaleFillAndForeignEntries(t *testing.T) {
	ctx := context.Background()
	repo := newBrandRepo()
	catalog, _, cache := newStorefrontServices(repo)
	query := dto.ListProductsQuery{Brand: "Vault"}
	key := brandPageKey("Vault")

	repo.onRead = func() { _ = catalog.InvalidateCatalogCache(ctx) }
	listSlugs(t, catalog, query)
	if _, ok := cache.data[key]; ok {
		t.Fatal("stale brand page was cached")
	}
	repo.onRead = nil

	for _, entry := range []string{
		"not json",
		`{"items":[{"slug":"other"}],"meta":{"total_items":1},"brand":"Other","generation":"` + cache.generation + `"}`,
	} {
		cache.data[key] = entry
		if got := listSlugs(t, catalog, query); got != "runner" {
			t.Fatalf("entry %s served %q", entry, got)
		}
	}

	cache.getErr = errors.New("redis down")
	if got := listSlugs(t, catalog, query); got != "runner" {
		t.Fatalf("fallback got=%q", got)
	}
}

func TestListBrandsUsesCache(t *testing.T) {
	ctx := context.Background()
	repo := &memoryCatalogRepo{brands: []entity.Brand{{Name: "Vault", ProductCount: 2}}}
	catalog, _, cache := newStorefrontServices(repo)

	for pass := 0; pass < 2; pass++ {
		items, err := catalog.ListBrands(ctx)
		if err != nil || len(items) != 1 || items[0] != (dto.BrandResponse{Name: "Vault", ProductCount: 2}) {
			t.Fatalf("pass %d items=%+v err=%v", pass, items, err)
		}
	}
	if repo.reads != 1 || repo.brandLimit != entity.MaxListedBrands {
		t.Fatalf("reads=%d limit=%d", repo.reads, repo.brandLimit)
	}

	repo.brands = nil
	if err := catalog.InvalidateCatalogCache(ctx); err != nil {
		t.Fatal(err)
	}
	for pass := 0; pass < 2; pass++ {
		items, err := catalog.ListBrands(ctx)
		if err != nil || items == nil || len(items) != 0 {
			t.Fatalf("empty list pass %d items=%#v err=%v", pass, items, err)
		}
	}
	if repo.reads != 2 {
		t.Fatalf("empty brand list should be cached, reads=%d", repo.reads)
	}

	cache.data[brandsCacheKey] = "null"
	if items, err := catalog.ListBrands(ctx); err != nil || items == nil {
		t.Fatalf("null cache entry items=%#v err=%v", items, err)
	}
}

func TestListBrandsFailures(t *testing.T) {
	ctx := context.Background()
	repo := &memoryCatalogRepo{brands: []entity.Brand{{Name: "Vault", ProductCount: 1}}}
	catalog, _, cache := newStorefrontServices(repo)

	repo.readErr = apperrors.Internal("failed to list brands", errors.New("db down"))
	_, err := catalog.ListBrands(ctx)
	assertKind(t, err, apperrors.KindInternal)
	if len(cache.data) != 0 {
		t.Fatal("failed read must not be cached")
	}

	repo.readErr = nil
	repo.onRead = func() { _ = catalog.InvalidateCatalogCache(ctx) }
	if _, err := catalog.ListBrands(ctx); err != nil {
		t.Fatal(err)
	}
	if len(cache.data) != 0 {
		t.Fatal("stale brand list was cached")
	}
}

func TestAdminBrandFollowsFilterRules(t *testing.T) {
	ctx := context.Background()
	categoryID := uuid.New()
	repo := &memoryCatalogRepo{categories: []entity.Category{{ID: categoryID, Slug: "running", IsStorefront: true}}}
	catalog, admin, cache := newStorefrontServices(repo)
	req := dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Runner",
		Description: "Lightweight daily trainer for easy miles.",
		BasePrice:   100000,
	}

	for _, bad := range []string{"  ", "Va\x00ult", strings.Repeat("a", entity.MaxBrandRunes+1)} {
		req.Brand = bad
		_, err := admin.CreateProduct(ctx, req)
		assertKind(t, err, apperrors.KindValidation)
	}

	if _, err := catalog.ListBrands(ctx); err != nil {
		t.Fatal(err)
	}
	req.Brand = " Vault "
	created, err := admin.CreateProduct(ctx, req)
	if err != nil || created.Brand != "Vault" {
		t.Fatalf("created=%+v err=%v", created, err)
	}
	if _, ok := cache.data[brandsCacheKey]; ok {
		t.Fatal("creating a product must invalidate the brand list")
	}
}
