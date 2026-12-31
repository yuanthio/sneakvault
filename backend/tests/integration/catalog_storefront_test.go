package integration_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogdto "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	orderdto "github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	orderservice "github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	reviewdto "github.com/yuanthio/sneakvault/backend/internal/modules/review/dto"
	reviewrepo "github.com/yuanthio/sneakvault/backend/internal/modules/review/repository"
	reviewservice "github.com/yuanthio/sneakvault/backend/internal/modules/review/service"
	wishlistdto "github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/dto"
	wishlistrepo "github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/repository"
	wishlistservice "github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func expectKind(t *testing.T, err error, kind apperrors.Kind) {
	t.Helper()
	if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != kind {
		t.Fatalf("expected %s, got %v", kind, err)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func seedCategory(t *testing.T, store *postgres.Store, slug string, storefront bool) uuid.UUID {
	t.Helper()
	id := uuid.New()
	cleanupFixture(t, store,
		fixtureStmt{`DELETE FROM products WHERE category_id = $1`, []any{id}},
		fixtureStmt{`DELETE FROM categories WHERE id = $1`, []any{id}},
	)
	execFixture(t, store, `INSERT INTO categories (id, name, slug, is_storefront) VALUES ($1, $2, $2, $3)`, id, slug, storefront)
	return id
}

func seedProduct(t *testing.T, store *postgres.Store, categoryID uuid.UUID, name, brand string, active bool, stocks ...int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	execFixture(t, store, `
		INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
		VALUES ($1, $2, $3, $4, $5, 'Storefront fixture shoe for catalog checks.', 100000, $6)`,
		id, categoryID, name, "fixture-"+id.String(), brand, active)
	for i, stock := range stocks {
		execFixture(t, store, `INSERT INTO product_variants (product_id, size, sku, stock) VALUES ($1, $2, $3, $4)`,
			id, fmt.Sprint(38+i), fmt.Sprintf("SKU-%s-%d", id, i), stock)
	}
	return id
}

func TestStorefrontMigrationHidesLegacyTestCategories(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	read := func(direction string) string {
		raw, err := os.ReadFile(filepath.Join(findMigrationsPath(t), "000018_category_storefront."+direction+".sql"))
		must(t, err)
		return string(raw)
	}

	// Everything runs in a transaction that is rolled back.
	tx, err := store.Pool().Begin(ctx)
	must(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, read("down"))
	must(t, err)

	suffix := uuid.NewString()[:8]
	cases := []struct {
		name, slug string
		storefront bool
	}{
		{"Race Cat " + suffix, "race-cat-" + suffix, false},
		{"Other", "coupon-race-" + suffix, false},
		{"Preview Cat " + suffix, "x1-" + suffix, false},
		{"  Kategori TES  ", "x2-" + suffix, false},
		{"Testing Category 12", "x3-" + suffix, false},
		{"dummy2", "x4-" + suffix, false},
		{"Contest", "contest-" + suffix, true},
		{"Testa Rossa", "testa-rossa-" + suffix, true},
		{"Race Cat", "race-cat-xyz", true},
	}
	ids := make([]uuid.UUID, len(cases))
	for i, tc := range cases {
		ids[i] = uuid.New()
		_, err := tx.Exec(ctx, `INSERT INTO categories (id, name, slug) VALUES ($1, $2, $3)`, ids[i], tc.name, tc.slug)
		must(t, err)
	}
	_, err = tx.Exec(ctx, read("up"))
	must(t, err)
	for i, tc := range cases {
		var got bool
		must(t, tx.QueryRow(ctx, `SELECT is_storefront FROM categories WHERE id = $1`, ids[i]).Scan(&got))
		if got != tc.storefront {
			t.Errorf("%q/%q is_storefront=%v want %v", tc.name, tc.slug, got, tc.storefront)
		}
	}
}

func TestStorefrontFilteringAndAdminSearch(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	repo := catalogrepo.NewCatalogRepository(store)
	catalog := catalogservice.NewCatalogService(repo, noopCache{}, zerolog.Nop())
	admin := catalogservice.NewAdminCatalogService(repo, catalog, nil, zerolog.Nop())

	tag := "sf" + uuid.NewString()[:8]
	visibleSlug, hiddenSlug := tag+"-open", tag+"-closed"
	visible := seedCategory(t, store, visibleSlug, true)
	hidden := seedCategory(t, store, hiddenSlug, false)
	stocked := seedProduct(t, store, visible, "Alpha 50%", tag, true, 0, 1, 3, 4)
	bare := seedProduct(t, store, visible, "Beta", tag, true)
	seedProduct(t, store, visible, "Gamma", tag, false, 5)
	seedProduct(t, store, hidden, "Delta", tag, true, 5)

	categories, err := catalog.ListCategories(ctx)
	must(t, err)
	for _, c := range categories {
		if c.Slug == hiddenSlug {
			t.Fatal("hidden category leaked into public list")
		}
	}
	all, err := admin.ListCategories(ctx)
	must(t, err)
	found := false
	for _, c := range all {
		found = found || (c.Slug == hiddenSlug && !c.IsStorefront)
	}
	if !found {
		t.Fatal("hidden category missing from admin list")
	}

	seen := map[string]catalogdto.ProductListItemResponse{}
	for page := 1; page <= 2; page++ {
		items, meta, err := catalog.ListProducts(ctx, catalogdto.ListProductsQuery{Search: strings.ToUpper(tag), Page: page, PageSize: 1})
		must(t, err)
		if len(items) != 1 || meta.TotalItems != 2 || meta.TotalPages != 2 {
			t.Fatalf("page %d items=%+v meta=%+v", page, items, meta)
		}
		seen[items[0].ID] = items[0]
	}
	if got := seen[stocked.String()]; got.TotalStock != 8 || got.AvailableSizeCount != 3 || got.LowStockSizeCount != 2 {
		t.Fatalf("stocked counts=%+v", got)
	}
	if got, ok := seen[bare.String()]; !ok || got.TotalStock != 0 || got.AvailableSizeCount != 0 || got.LowStockSizeCount != 0 || got.MinPrice != 100000 {
		t.Fatalf("bare product=%+v", got)
	}

	yes, no := true, false
	low, high := int64(50000), int64(200000)
	publicCases := []struct {
		query catalogdto.ListProductsQuery
		want  int64
	}{
		{catalogdto.ListProductsQuery{Category: hiddenSlug}, 0},
		{catalogdto.ListProductsQuery{Category: hidden.String()}, 0},
		{catalogdto.ListProductsQuery{Category: visibleSlug, Sort: "price_asc", MinPrice: &low, MaxPrice: &high}, 2},
		{catalogdto.ListProductsQuery{Category: visible.String(), Sort: "price_desc", InStock: &yes, Size: "39"}, 1},
		{catalogdto.ListProductsQuery{Category: visibleSlug, Search: "50%"}, 1},
		{catalogdto.ListProductsQuery{Category: visibleSlug, Search: "_"}, 0},
		{catalogdto.ListProductsQuery{Category: visibleSlug, Search: `\`}, 0},
	}
	for _, tc := range publicCases {
		items, meta, err := catalog.ListProducts(ctx, tc.query)
		must(t, err)
		if meta.TotalItems != tc.want || int64(len(items)) != tc.want {
			t.Errorf("public %+v total=%d want %d", tc.query, meta.TotalItems, tc.want)
		}
	}
	items, meta, err := catalog.ListProducts(ctx, catalogdto.ListProductsQuery{Category: visibleSlug, Page: math.MaxInt})
	must(t, err)
	if len(items) != 0 || meta.TotalItems != 2 {
		t.Fatalf("overflow page items=%d meta=%+v", len(items), meta)
	}

	adminCases := []struct {
		query catalogdto.AdminListProductsQuery
		want  int64
	}{
		{catalogdto.AdminListProductsQuery{Search: tag}, 4},
		{catalogdto.AdminListProductsQuery{Search: tag, IsActive: &yes}, 3},
		{catalogdto.AdminListProductsQuery{Search: tag, IsActive: &no}, 1},
		{catalogdto.AdminListProductsQuery{Category: hiddenSlug}, 1},
		{catalogdto.AdminListProductsQuery{Category: visible.String(), Search: "gamma", IsActive: &no}, 1},
		{catalogdto.AdminListProductsQuery{Category: visibleSlug, Search: "gamma", IsActive: &yes}, 0},
		{catalogdto.AdminListProductsQuery{Category: visibleSlug, Search: "%"}, 1},
	}
	for _, tc := range adminCases {
		items, meta, err := admin.ListProducts(ctx, tc.query)
		must(t, err)
		if meta.TotalItems != tc.want || int64(len(items)) != tc.want {
			t.Errorf("admin %+v total=%d want %d", tc.query, meta.TotalItems, tc.want)
		}
	}
	adminItems, _, err := admin.ListProducts(ctx, catalogdto.AdminListProductsQuery{Category: visibleSlug, Search: "alpha"})
	must(t, err)
	if len(adminItems) != 1 || adminItems[0].AvailableSizeCount != 3 || adminItems[0].LowStockSizeCount != 2 || !adminItems[0].IsActive {
		t.Fatalf("admin item=%+v", adminItems)
	}
	_, meta, err = admin.ListProducts(ctx, catalogdto.AdminListProductsQuery{})
	must(t, err)
	if meta.TotalItems < 4 {
		t.Fatalf("unfiltered admin total=%d", meta.TotalItems)
	}

	updated, err := admin.UpdateCategory(ctx, hidden, catalogdto.UpsertCategoryRequest{Name: "Renamed", Slug: hiddenSlug})
	must(t, err)
	if updated.IsStorefront {
		t.Fatal("omitted is_storefront must keep the category hidden")
	}
	_, err = admin.UpdateCategory(ctx, hidden, catalogdto.UpsertCategoryRequest{Name: "Dup", Slug: visibleSlug})
	expectKind(t, err, apperrors.KindConflict)
	updated, err = admin.UpdateCategory(ctx, hidden, catalogdto.UpsertCategoryRequest{Name: "Renamed", Slug: hiddenSlug, IsStorefront: &yes})
	must(t, err)
	if !updated.IsStorefront {
		t.Fatal("expected category to be shown")
	}
	_, meta, err = catalog.ListProducts(ctx, catalogdto.ListProductsQuery{Category: hiddenSlug})
	must(t, err)
	if meta.TotalItems != 1 {
		t.Fatalf("shown category total=%d", meta.TotalItems)
	}
}

func TestHidingCategoryInvalidatesRedisCache(t *testing.T) {
	store := openIntegrationStore(t)
	cache := openIsolatedCache(t)
	ctx := context.Background()
	repo := catalogrepo.NewCatalogRepository(store)
	catalog := catalogservice.NewCatalogService(repo, cache, zerolog.Nop())
	admin := catalogservice.NewAdminCatalogService(repo, catalog, nil, zerolog.Nop())

	slug := "cache-" + uuid.NewString()[:8]
	id := seedCategory(t, store, slug, true)
	product := seedProduct(t, store, id, "Cached", "Brand", true, 2)
	listed := func() (bool, bool) {
		categories, err := catalog.ListCategories(ctx)
		must(t, err)
		products, _, err := catalog.ListProducts(ctx, catalogdto.ListProductsQuery{})
		must(t, err)
		hasCategory, hasProduct := false, false
		for _, c := range categories {
			hasCategory = hasCategory || c.Slug == slug
		}
		for _, p := range products {
			hasProduct = hasProduct || p.ID == product.String()
		}
		return hasCategory, hasProduct
	}
	if c, p := listed(); !c || !p {
		t.Fatalf("before hide category=%v product=%v", c, p)
	}
	hide := false
	_, err := admin.UpdateCategory(ctx, id, catalogdto.UpsertCategoryRequest{Name: slug, Slug: slug, IsStorefront: &hide})
	must(t, err)
	if c, p := listed(); c || p {
		t.Fatalf("after hide category=%v product=%v", c, p)
	}
}

type purchaseFixture struct {
	store                        *postgres.Store
	userID, addressID, variantID uuid.UUID
	productID, categoryID        uuid.UUID
	slug                         string
	repo                         catalogrepo.CatalogRepository
	catalog                      *catalogservice.CatalogService
	orders                       *orderservice.OrderService
	req                          orderdto.CheckoutRequest
}

func newPurchaseFixture(t *testing.T) *purchaseFixture {
	t.Helper()
	f := &purchaseFixture{store: openIntegrationStore(t)}
	f.userID, f.addressID, f.variantID = seedCheckoutFixture(t, f.store, 5)
	must(t, f.store.Pool().QueryRow(context.Background(), `
		SELECT p.id, p.category_id, p.slug FROM product_variants v JOIN products p ON p.id = v.product_id WHERE v.id = $1`,
		f.variantID).Scan(&f.productID, &f.categoryID, &f.slug))
	f.repo = catalogrepo.NewCatalogRepository(f.store)
	f.catalog = catalogservice.NewCatalogService(f.repo, noopCache{}, zerolog.Nop())
	f.orders = orderservice.NewOrderService(orderrepo.NewOrderRepository(f.store), addressLookup{f.store}, userLookup{f.store},
		f.catalog, f.catalog, f.catalog, stubSnap{}, orderrepo.NewShippingRateRepository(f.store), f.store, zerolog.Nop())
	f.req = orderdto.CheckoutRequest{AddressID: f.addressID, Items: []orderdto.CheckoutItemRequest{{ProductVariantID: f.variantID, Quantity: 1}}}
	return f
}

func (f *purchaseFixture) setStorefront(t *testing.T, value bool) {
	t.Helper()
	execFixture(t, f.store, `UPDATE categories SET is_storefront = $2 WHERE id = $1`, f.categoryID, value)
}

func (f *purchaseFixture) stock(t *testing.T) int {
	t.Helper()
	variant, err := f.repo.GetVariantByID(context.Background(), f.variantID)
	must(t, err)
	return variant.Stock
}

func TestHiddenProductDirectAccess(t *testing.T) {
	f := newPurchaseFixture(t)
	ctx := context.Background()
	wishlistRepo := wishlistrepo.NewWishlistRepository(f.store)
	wishlist := wishlistservice.NewWishlistService(wishlistRepo)
	reviews := reviewservice.NewReviewService(reviewrepo.NewReviewRepository(f.store),
		catalogrepo.NewReviewProductReader(f.store), orderrepo.NewReviewPurchaseReader(f.store))
	add := wishlistdto.AddWishlistRequest{ProductID: f.productID.String()}

	must(t, wishlist.Add(ctx, f.userID, add))
	expectKind(t, wishlist.Add(ctx, f.userID, add), apperrors.KindConflict)
	_, err := f.catalog.GetProductBySlug(ctx, f.slug)
	must(t, err)
	_, err = f.orders.Quote(ctx, f.userID, f.req)
	must(t, err)
	pending, err := f.orders.Checkout(ctx, f.userID, f.req)
	must(t, err)
	delivered, err := f.orders.Checkout(ctx, f.userID, f.req)
	must(t, err)
	execFixture(t, f.store, `UPDATE orders SET status = 'DELIVERED', paid_at = NOW() WHERE order_number = $1`, delivered.OrderNumber)

	f.setStorefront(t, false)

	_, err = f.repo.GetProductBySlug(ctx, f.slug)
	expectKind(t, err, apperrors.KindNotFound)
	_, _, err = reviews.ListPublic(ctx, f.slug, 1, 20)
	expectKind(t, err, apperrors.KindNotFound)
	review := reviewdto.CreateReviewRequest{ProductID: f.productID.String(), OrderNumber: delivered.OrderNumber, Rating: 5}
	_, err = reviews.Create(ctx, f.userID, review)
	expectKind(t, err, apperrors.KindNotFound)

	saved, err := wishlist.List(ctx, f.userID)
	must(t, err)
	if len(saved) != 0 {
		t.Fatalf("wishlist still shows %+v", saved)
	}
	expectKind(t, wishlist.Add(ctx, f.userID, add), apperrors.KindNotFound)
	must(t, wishlist.Remove(ctx, f.userID, f.productID))
	expectKind(t, wishlistRepo.Add(ctx, f.userID, f.productID), apperrors.KindNotFound)

	_, err = f.orders.Quote(ctx, f.userID, f.req)
	expectKind(t, err, apperrors.KindConflict)
	_, err = f.orders.Checkout(ctx, f.userID, f.req)
	expectKind(t, err, apperrors.KindConflict)
	err = f.store.WithinTransaction(ctx, func(txCtx context.Context) error { return f.repo.ReserveStock(txCtx, f.variantID, 1) })
	expectKind(t, err, apperrors.KindConflict)
	if got := f.stock(t); got != 3 {
		t.Fatalf("stock=%d want 3", got)
	}

	history, _, err := f.orders.List(ctx, f.userID, 1, 20)
	must(t, err)
	if len(history) != 2 {
		t.Fatalf("history=%d want 2", len(history))
	}
	detail, err := f.orders.Get(ctx, f.userID, pending.OrderNumber)
	must(t, err)
	if len(detail.Items) != 1 {
		t.Fatalf("order detail=%+v", detail)
	}
	_, err = f.orders.Cancel(ctx, f.userID, pending.OrderNumber)
	must(t, err)
	if got := f.stock(t); got != 4 {
		t.Fatalf("stock after cancel=%d want 4", got)
	}
	report, err := orderrepo.NewOrderRepository(f.store).ReportSales(ctx, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), []string{"DELIVERED"}, 100)
	must(t, err)
	inReport := false
	for _, sale := range report.TopProducts {
		inReport = inReport || sale.ProductID == f.productID
	}
	if !inReport {
		t.Fatal("hidden product missing from sales report")
	}
	adminDetail, err := f.repo.GetProductByID(ctx, f.productID)
	must(t, err)
	if adminDetail.Category.IsStorefront || !adminDetail.Product.IsActive {
		t.Fatalf("admin detail=%+v", adminDetail)
	}

	f.setStorefront(t, true)
	_, err = reviews.Create(ctx, f.userID, review)
	must(t, err)
	public, _, err := reviews.ListPublic(ctx, f.slug, 1, 20)
	must(t, err)
	if public.ReviewCount != 1 {
		t.Fatalf("review count=%d", public.ReviewCount)
	}
}

func TestStockChangeInvalidatesCacheAfterCommit(t *testing.T) {
	f := newPurchaseFixture(t)
	cache := openIsolatedCache(t)
	catalog := catalogservice.NewCatalogService(f.repo, cache, zerolog.Nop())
	ctx := context.Background()
	const key = "catalog:products:first-page:v3"
	cached := func() bool {
		_, err := cache.Get(ctx, key)
		return err == nil
	}
	_, _, err := catalog.ListProducts(ctx, catalogdto.ListProductsQuery{})
	must(t, err)

	rollback := errors.New("rollback")
	err = f.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		must(t, catalog.ReserveStock(txCtx, f.variantID, 1))
		return rollback
	})
	if !errors.Is(err, rollback) || !cached() {
		t.Fatalf("rollback should keep the cache: %v", err)
	}
	must(t, f.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		must(t, catalog.ReserveStock(txCtx, f.variantID, 1))
		if !cached() {
			t.Error("cache invalidated before commit")
		}
		return nil
	}))
	if cached() {
		t.Fatal("cache not invalidated after commit")
	}
}

func TestReserveStockWaitsForConcurrentHide(t *testing.T) {
	f := newPurchaseFixture(t)
	ctx := context.Background()

	tx, err := f.store.Pool().Begin(ctx)
	must(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `UPDATE categories SET is_storefront = FALSE WHERE id = $1`, f.categoryID)
	must(t, err)

	done := make(chan error, 1)
	go func() {
		done <- f.store.WithinTransaction(ctx, func(txCtx context.Context) error {
			return f.repo.ReserveStock(txCtx, f.variantID, 1)
		})
	}()
	select {
	case err := <-done:
		t.Fatalf("reservation did not wait for the pending hide: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	must(t, tx.Commit(ctx))
	expectKind(t, <-done, apperrors.KindConflict)
	if got := f.stock(t); got != 5 {
		t.Fatalf("stock=%d want 5", got)
	}
}
