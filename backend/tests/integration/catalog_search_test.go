package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogdto "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	catalogentity "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
)

func setDescription(t *testing.T, store *postgres.Store, id uuid.UUID, description string) {
	t.Helper()
	execFixture(t, store, `UPDATE products SET description = $2 WHERE id = $1`, id, description)
}

func setSKU(t *testing.T, store *postgres.Store, id uuid.UUID, size, sku string) {
	t.Helper()
	execFixture(t, store, `UPDATE product_variants SET sku = $3 WHERE product_id = $1 AND size = $2`, id, size, sku)
}

func expectCatalogTotal(t *testing.T, catalog *catalogservice.CatalogService, query catalogdto.ListProductsQuery, want int64) {
	t.Helper()
	items, meta, err := catalog.ListProducts(context.Background(), query)
	must(t, err)
	if meta.TotalItems != want || int64(len(items)) != want {
		t.Errorf("%+v total=%d items=%d want %d", query, meta.TotalItems, len(items), want)
	}
}

func TestCatalogSearchCoversDescriptionAndSKU(t *testing.T) {
	store := openIntegrationStore(t)
	repo := catalogrepo.NewCatalogRepository(store)
	catalog := catalogservice.NewCatalogService(repo, noopCache{}, zerolog.Nop())
	admin := catalogservice.NewAdminCatalogService(repo, catalog, nil, zerolog.Nop())

	tag := "s" + uuid.NewString()[:8]
	visible := seedCategory(t, store, tag+"-open", true)
	hidden := seedCategory(t, store, tag+"-closed", false)

	shoe := seedProduct(t, store, visible, tag+"name", tag+"brand", true, 3, 0)
	setDescription(t, store, shoe, "Breathable "+tag+`mesh upper with 100%_cotton\lining.`)
	setSKU(t, store, shoe, "38", strings.ToUpper(tag)+"-SKU-38")
	setSKU(t, store, shoe, "39", strings.ToUpper(tag)+"-SKU-39")
	seedProduct(t, store, visible, "Unrelated", tag+"other", true, 1)

	inactive := seedProduct(t, store, visible, "Inactive", tag+"brand", false, 1)
	concealed := seedProduct(t, store, hidden, "Concealed", tag+"brand", true, 1)
	for i, id := range []uuid.UUID{inactive, concealed} {
		setDescription(t, store, id, "Hidden "+tag+"secret description text.")
		setSKU(t, store, id, "38", tag+"-SECRET-"+string(rune('A'+i)))
	}

	for _, search := range []string{tag + "name", tag + "BRAND", tag + "mesh", tag + "-sku", tag + "-sku-39"} {
		expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Search: search}, 1)
	}
	for _, search := range []string{tag + "secret", tag + "-secret", tag + "%mesh", tag + "_mesh", "' OR '1'='1"} {
		expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Search: search}, 0)
	}
	for _, search := range []string{"100%_cotton", `cotton\lining`} {
		expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Search: search, Category: visible.String()}, 1)
	}
	// A SKU match returns the whole product, so stock still covers every size.
	items, _, err := catalog.ListProducts(context.Background(), catalogdto.ListProductsQuery{Search: tag + "-sku-39"})
	must(t, err)
	if len(items) != 1 || items[0].TotalStock != 3 {
		t.Fatalf("sku match items=%+v", items)
	}

	_, meta, err := admin.ListProducts(context.Background(), catalogdto.AdminListProductsQuery{Search: tag + "mesh"})
	must(t, err)
	if meta.TotalItems != 0 {
		t.Fatalf("admin search should stay on name and brand, total=%d", meta.TotalItems)
	}
}

func brandCounts(t *testing.T, catalog *catalogservice.CatalogService) map[string]int64 {
	t.Helper()
	brands, err := catalog.ListBrands(context.Background())
	must(t, err)
	counts := make(map[string]int64, len(brands))
	for _, brand := range brands {
		counts[brand.Name] = brand.ProductCount
	}
	return counts
}

func TestCatalogBrandFilterAndOptions(t *testing.T) {
	store := openIntegrationStore(t)
	repo := catalogrepo.NewCatalogRepository(store)
	catalog := catalogservice.NewCatalogService(repo, noopCache{}, zerolog.Nop())

	tag := "B" + uuid.NewString()[:8]
	brand := tag + " Vault"
	visible := seedCategory(t, store, strings.ToLower(tag)+"-open", true)
	hidden := seedCategory(t, store, strings.ToLower(tag)+"-closed", false)

	seedProduct(t, store, visible, "One", brand, true, 2)
	seedProduct(t, store, visible, "Two", "\u00a0 "+strings.ToLower(brand)+"\t", true, 0)
	seedProduct(t, store, visible, "Three", brand+" Pro", true, 1)
	seedProduct(t, store, visible, "Four", brand, false, 1)
	seedProduct(t, store, visible, "Five", tag+" Inactive", false, 1)
	seedProduct(t, store, hidden, "Six", tag+" Hidden", true, 1)
	seedProduct(t, store, hidden, "Seven", brand, true, 1)
	seedProduct(t, store, visible, "Blank", "  ", true)
	tooLong := tag + strings.Repeat("x", catalogentity.MaxBrandRunes)
	seedProduct(t, store, visible, "Long", tooLong, true)

	yes := true
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: brand}, 2)
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: "  " + strings.ToUpper(brand) + " "}, 2)
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: brand, InStock: &yes}, 1)
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: brand, Search: "two"}, 1)
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: brand, Search: "three"}, 0)
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: brand, Category: hidden.String()}, 0)
	for _, miss := range []string{tag, tag + "%", tag + " Inactive", tag + " Hidden", "' OR 1=1 --"} {
		expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: miss}, 0)
	}

	items, meta, err := catalog.ListProducts(context.Background(), catalogdto.ListProductsQuery{Brand: brand, Page: 2, PageSize: 1})
	must(t, err)
	if len(items) != 1 || meta.TotalItems != 2 || meta.TotalPages != 2 {
		t.Fatalf("paged items=%d meta=%+v", len(items), meta)
	}

	counts := brandCounts(t, catalog)
	if counts[brand] != 2 || counts[brand+" Pro"] != 1 {
		t.Fatalf("brand counts=%v", counts)
	}
	for name, count := range counts {
		if strings.TrimSpace(name) == "" || name == tooLong || name == tag+" Inactive" || name == tag+" Hidden" {
			t.Errorf("unexpected brand option %q", name)
		}
		// Every option must filter to exactly the products it counts.
		_, meta, err := catalog.ListProducts(context.Background(), catalogdto.ListProductsQuery{Brand: name})
		must(t, err)
		if meta.TotalItems != count {
			t.Errorf("brand %q count=%d filtered=%d", name, count, meta.TotalItems)
		}
	}

	limited, err := repo.ListBrands(context.Background(), 1)
	must(t, err)
	if len(limited) != 1 {
		t.Fatalf("limited brands=%d", len(limited))
	}
}

func TestBrandTrimmingMatchesGo(t *testing.T) {
	store := openIntegrationStore(t)
	repo := catalogrepo.NewCatalogRepository(store)
	catalog := catalogservice.NewCatalogService(repo, noopCache{}, zerolog.Nop())

	var spaces strings.Builder
	for r := rune(0); r <= 0x3000; r++ {
		if unicode.IsSpace(r) {
			spaces.WriteRune(r)
		}
	}
	tag := "T" + uuid.NewString()[:8]
	category := seedCategory(t, store, strings.ToLower(tag), true)
	seedProduct(t, store, category, "Padded", spaces.String()+tag+spaces.String(), true)

	if got := brandCounts(t, catalog)[tag]; got != 1 {
		t.Fatalf("trimmed brand count=%d", got)
	}
	expectCatalogTotal(t, catalog, catalogdto.ListProductsQuery{Brand: tag}, 1)
}

func TestBrandCacheFollowsStorefrontChanges(t *testing.T) {
	store := openIntegrationStore(t)
	cache := openIsolatedCache(t)
	ctx := context.Background()
	repo := catalogrepo.NewCatalogRepository(store)
	catalog := catalogservice.NewCatalogService(repo, cache, zerolog.Nop())
	admin := catalogservice.NewAdminCatalogService(repo, catalog, nil, zerolog.Nop())

	slug := "bc-" + uuid.NewString()[:8]
	category := seedCategory(t, store, slug, true)
	product := seedProduct(t, store, category, "Cached", slug, true, 2)
	query := catalogdto.ListProductsQuery{Brand: slug}

	check := func(want int64) {
		t.Helper()
		expectCatalogTotal(t, catalog, query, want)
		if got := brandCounts(t, catalog)[slug]; got != want {
			t.Fatalf("brand count=%d want %d", got, want)
		}
	}
	check(1)
	keys, err := cache.client.Raw().Keys(ctx, cache.prefix+"catalog:products:first-page:v3:brand:*").Result()
	must(t, err)
	if len(keys) != 1 {
		t.Fatalf("brand cache keys=%v", keys)
	}

	for _, shown := range []bool{false, true} {
		_, err := admin.UpdateCategory(ctx, category, catalogdto.UpsertCategoryRequest{Name: slug, Slug: slug, IsStorefront: &shown})
		must(t, err)
		if shown {
			check(1)
		} else {
			check(0)
		}
	}
	must(t, admin.DeactivateProduct(ctx, product))
	check(0)
}

func TestBrandIndexMigrationRoundTrip(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	tx, err := store.Pool().Begin(ctx)
	must(t, err)
	defer func() { _ = tx.Rollback(ctx) }()

	for _, step := range []struct {
		direction string
		exists    bool
	}{{"down", false}, {"up", true}} {
		raw, err := os.ReadFile(filepath.Join(findMigrationsPath(t), "000019_products_brand_filter_index."+step.direction+".sql"))
		must(t, err)
		_, err = tx.Exec(ctx, string(raw))
		must(t, err)
		var exists bool
		must(t, tx.QueryRow(ctx, `SELECT to_regclass('idx_products_brand_key') IS NOT NULL`).Scan(&exists))
		if exists != step.exists {
			t.Fatalf("after %s index exists=%v", step.direction, exists)
		}
	}
}
