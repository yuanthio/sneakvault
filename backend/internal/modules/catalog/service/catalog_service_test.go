package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryCache struct {
	data       map[string]string
	generation string
	getErr     error
	invalidErr error
}

func newMemoryCache() *memoryCache {
	return &memoryCache{data: make(map[string]string)}
}

func (c *memoryCache) SetIfGeneration(_ context.Context, _, generation, key, value string, _ time.Duration) (bool, error) {
	if generation != c.generation {
		return false, nil
	}
	if key == catalogGenerationKey {
		c.generation = value
		return true, nil
	}
	c.data[key] = value
	return true, nil
}

func (c *memoryCache) InvalidateGeneration(ctx context.Context, _, generation string, _ time.Duration, keys ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.invalidErr != nil {
		return c.invalidErr
	}
	c.generation = generation
	return c.Delete(ctx, keys...)
}

func (c *memoryCache) Get(_ context.Context, key string) (string, error) {
	if c.getErr != nil {
		return "", c.getErr
	}
	if key == catalogGenerationKey && c.generation != "" {
		return c.generation, nil
	}
	value, ok := c.data[key]
	if !ok {
		return "", redis.ErrCacheMiss
	}
	return value, nil
}

func (c *memoryCache) Set(_ context.Context, key string, value string, _ time.Duration) error {
	c.data[key] = value
	return nil
}

func (c *memoryCache) Delete(_ context.Context, keys ...string) error {
	for _, key := range keys {
		delete(c.data, key)
	}
	return nil
}

type memoryCatalogRepo struct {
	categories []entity.Category
	products   []entity.ProductListItem
	details    map[string]*entity.ProductDetail
	variants   map[uuid.UUID]*entity.ProductVariant
	images     map[uuid.UUID]*entity.ProductImage

	adminQuery dto.AdminListProductsQuery
	onRead     func()

	brands     []entity.Brand
	brandLimit int
	query      dto.ListProductsQuery
	reads      int
	readErr    error
}

func (r *memoryCatalogRepo) ListBrands(_ context.Context, limit int) ([]entity.Brand, error) {
	r.reads++
	r.brandLimit = limit
	if r.readErr != nil {
		return nil, r.readErr
	}
	items := append([]entity.Brand{}, r.brands...)
	if r.onRead != nil {
		r.onRead()
	}
	return items, nil
}

func (r *memoryCatalogRepo) ListCategories(context.Context) ([]entity.Category, error) {
	items := append([]entity.Category{}, r.categories...)
	if r.onRead != nil {
		r.onRead()
	}
	return items, nil
}

func (r *memoryCatalogRepo) ListAdminCategories(context.Context) ([]entity.Category, error) {
	return append([]entity.Category{}, r.categories...), nil
}

func (r *memoryCatalogRepo) ListProducts(_ context.Context, query dto.ListProductsQuery) ([]entity.ProductListItem, int64, error) {
	r.reads++
	r.query = query
	if r.readErr != nil {
		return nil, 0, r.readErr
	}
	items := make([]entity.ProductListItem, 0, len(r.products))
	for _, item := range r.products {
		if query.Brand == "" || strings.EqualFold(strings.TrimSpace(item.Brand), query.Brand) {
			items = append(items, item)
		}
	}
	if r.onRead != nil {
		r.onRead()
	}
	return items, int64(len(items)), nil
}

func (r *memoryCatalogRepo) GetProductBySlug(_ context.Context, slug string) (*entity.ProductDetail, error) {
	detail, ok := r.details[slug]
	if !ok {
		return nil, apperrors.NotFound("product not found")
	}
	clone := *detail
	return &clone, nil
}

func (r *memoryCatalogRepo) GetVariantByID(_ context.Context, variantID uuid.UUID) (*entity.ProductVariant, error) {
	variant, ok := r.variants[variantID]
	if !ok {
		return nil, apperrors.NotFound("variant not found")
	}
	clone := *variant
	return &clone, nil
}

func (r *memoryCatalogRepo) GetVariantSellable(context.Context, uuid.UUID) (*contracts.SellableVariant, error) {
	return nil, apperrors.NotFound("variant not found")
}

func (r *memoryCatalogRepo) ReserveStock(_ context.Context, variantID uuid.UUID, quantity int) error {
	variant, ok := r.variants[variantID]
	if !ok {
		return apperrors.NotFound("variant not found")
	}
	if variant.Stock < quantity {
		return apperrors.Conflict("insufficient stock for selected size")
	}
	variant.Stock -= quantity
	return nil
}

func (r *memoryCatalogRepo) ReleaseStock(_ context.Context, variantID uuid.UUID, quantity int) error {
	variant, ok := r.variants[variantID]
	if !ok {
		return apperrors.NotFound("variant not found")
	}
	variant.Stock += quantity
	return nil
}

func (r *memoryCatalogRepo) GetCategoryByID(_ context.Context, id uuid.UUID) (*entity.Category, error) {
	for _, category := range r.categories {
		if category.ID == id {
			clone := category
			return &clone, nil
		}
	}
	return nil, apperrors.NotFound("category not found")
}
func (r *memoryCatalogRepo) CreateCategory(_ context.Context, category *entity.Category) error {
	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}
	r.categories = append(r.categories, *category)
	return nil
}
func (r *memoryCatalogRepo) UpdateCategory(_ context.Context, category *entity.Category, isStorefront *bool) error {
	for i, existing := range r.categories {
		if existing.ID == category.ID {
			category.IsStorefront = existing.IsStorefront
			if isStorefront != nil {
				category.IsStorefront = *isStorefront
			}
			r.categories[i] = *category
			return nil
		}
	}
	return apperrors.NotFound("category not found")
}
func (r *memoryCatalogRepo) DeleteCategory(_ context.Context, id uuid.UUID) error {
	next := r.categories[:0]
	found := false
	for _, category := range r.categories {
		if category.ID == id {
			found = true
			continue
		}
		next = append(next, category)
	}
	if !found {
		return apperrors.NotFound("category not found")
	}
	r.categories = next
	return nil
}
func (r *memoryCatalogRepo) ListAdminProducts(_ context.Context, query dto.AdminListProductsQuery) ([]entity.ProductListItem, int64, error) {
	r.adminQuery = query
	return append([]entity.ProductListItem{}, r.products...), int64(len(r.products)), nil
}
func (r *memoryCatalogRepo) GetProductByID(_ context.Context, id uuid.UUID) (*entity.ProductDetail, error) {
	for _, detail := range r.details {
		if detail.Product.ID == id {
			clone := *detail
			return &clone, nil
		}
	}
	return nil, apperrors.NotFound("product not found")
}
func (r *memoryCatalogRepo) CreateProduct(_ context.Context, product *entity.Product) error {
	if r.details == nil {
		r.details = map[string]*entity.ProductDetail{}
	}
	if product.ID == uuid.Nil {
		product.ID = uuid.New()
	}
	r.details[product.Slug] = &entity.ProductDetail{Product: *product}
	return nil
}
func (r *memoryCatalogRepo) UpdateProduct(_ context.Context, product *entity.Product) error {
	for slug, detail := range r.details {
		if detail.Product.ID == product.ID {
			detail.Product = *product
			if slug != product.Slug {
				delete(r.details, slug)
				r.details[product.Slug] = detail
			}
			return nil
		}
	}
	return apperrors.NotFound("product not found")
}
func (r *memoryCatalogRepo) DeactivateProduct(_ context.Context, id uuid.UUID) error {
	for _, detail := range r.details {
		if detail.Product.ID == id {
			detail.Product.IsActive = false
			return nil
		}
	}
	return apperrors.NotFound("product not found")
}
func (r *memoryCatalogRepo) CreateVariant(_ context.Context, variant *entity.ProductVariant) error {
	if r.variants == nil {
		r.variants = map[uuid.UUID]*entity.ProductVariant{}
	}
	if variant.ID == uuid.Nil {
		variant.ID = uuid.New()
	}
	clone := *variant
	r.variants[variant.ID] = &clone
	return nil
}
func (r *memoryCatalogRepo) UpdateVariant(_ context.Context, variant *entity.ProductVariant) error {
	if _, ok := r.variants[variant.ID]; !ok {
		return apperrors.NotFound("variant not found")
	}
	clone := *variant
	r.variants[variant.ID] = &clone
	return nil
}
func (r *memoryCatalogRepo) AddProductImage(ctx context.Context, image *entity.ProductImage) error {
	if r.images == nil {
		r.images = map[uuid.UUID]*entity.ProductImage{}
	}
	if image.IsPrimary {
		_ = r.ClearPrimaryImages(ctx, image.ProductID)
	}
	clone := *image
	r.images[image.ID] = &clone
	for _, detail := range r.details {
		if detail.Product.ID == image.ProductID {
			detail.Images = append(detail.Images, clone)
		}
	}
	return nil
}
func (r *memoryCatalogRepo) GetProductImage(_ context.Context, imageID uuid.UUID) (*entity.ProductImage, error) {
	image, ok := r.images[imageID]
	if !ok {
		return nil, apperrors.NotFound("product image not found")
	}
	clone := *image
	return &clone, nil
}
func (r *memoryCatalogRepo) DeleteProductImage(_ context.Context, imageID uuid.UUID) error {
	if _, ok := r.images[imageID]; !ok {
		return apperrors.NotFound("product image not found")
	}
	delete(r.images, imageID)
	return nil
}
func (r *memoryCatalogRepo) ClearPrimaryImages(_ context.Context, productID uuid.UUID) error {
	for _, image := range r.images {
		if image.ProductID == productID {
			image.IsPrimary = false
		}
	}
	return nil
}
func (r *memoryCatalogRepo) SetPrimaryImage(_ context.Context, productID, imageID uuid.UUID) error {
	image, ok := r.images[imageID]
	if !ok || image.ProductID != productID {
		return apperrors.NotFound("product image not found")
	}
	for _, item := range r.images {
		if item.ProductID == productID {
			item.IsPrimary = item.ID == imageID
		}
	}
	return nil
}
func (r *memoryCatalogRepo) CountProducts(context.Context) (int64, error) {
	return int64(len(r.details)), nil
}
func (r *memoryCatalogRepo) ListLowStockVariants(_ context.Context, maxStock int) ([]contracts.LowStockVariant, error) {
	items := make([]contracts.LowStockVariant, 0)
	for _, variant := range r.variants {
		if variant.Stock > maxStock {
			continue
		}
		row := contracts.LowStockVariant{
			ProductID: variant.ProductID,
			VariantID: variant.ID,
			Size:      variant.Size,
			SKU:       variant.SKU,
			Stock:     variant.Stock,
		}
		for _, detail := range r.details {
			if detail.Product.ID == variant.ProductID {
				row.ProductName = detail.Product.Name
				row.ProductSlug = detail.Product.Slug
				break
			}
		}
		items = append(items, row)
	}
	return items, nil
}

func TestListCategoriesUsesCache(t *testing.T) {
	categoryID := uuid.New()
	repo := &memoryCatalogRepo{
		categories: []entity.Category{{
			ID:           categoryID,
			Name:         "Running",
			Slug:         "running",
			IsStorefront: true,
		}},
	}
	cache := newMemoryCache()
	svc := NewCatalogService(repo, cache, zerolog.Nop())

	first, err := svc.ListCategories(context.Background())
	if err != nil {
		t.Fatalf("list categories: %v", err)
	}
	if len(first) != 1 || first[0].Slug != "running" {
		t.Fatalf("unexpected categories: %+v", first)
	}
	if _, ok := cache.data[categoriesCacheKey]; !ok {
		t.Fatal("expected categories cache to be populated")
	}

	repo.categories = nil
	start := time.Now()
	second, err := svc.ListCategories(context.Background())
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("cached list categories: %v", err)
	}
	if len(second) != 1 {
		t.Fatal("expected cached categories to be returned")
	}
	// NFR: Redis cache hits should stay well under 50ms locally; in-memory path is a floor check.
	if elapsed > 50*time.Millisecond {
		t.Fatalf("cache hit took %s, want < 50ms", elapsed)
	}
}

func TestReserveStockInvalidatesCache(t *testing.T) {
	variantID := uuid.New()
	repo := &memoryCatalogRepo{
		variants: map[uuid.UUID]*entity.ProductVariant{
			variantID: {ID: variantID, Stock: 3},
		},
	}
	cache := newMemoryCache()
	cache.data[categoriesCacheKey] = "[]"
	cache.data[productsFirstPageKey] = "{}"
	svc := NewCatalogService(repo, cache, zerolog.Nop())

	if err := svc.ReserveStock(context.Background(), variantID, 1); err != nil {
		t.Fatalf("reserve stock: %v", err)
	}
	if repo.variants[variantID].Stock != 2 {
		t.Fatalf("expected stock 2, got %d", repo.variants[variantID].Stock)
	}
	if len(cache.data) != 0 {
		t.Fatal("expected catalog cache to be invalidated")
	}
}

func TestParseOptionalQueryHelpers(t *testing.T) {
	t.Parallel()

	if v, err := ParseOptionalInt64(""); err != nil || v != nil {
		t.Fatalf("empty int64: got %v %v", v, err)
	}
	got, err := ParseOptionalInt64("1500000")
	if err != nil || got == nil || *got != 1_500_000 {
		t.Fatalf("parse int64: got %v %v", got, err)
	}
	if _, err := ParseOptionalInt64("nope"); err == nil {
		t.Fatal("expected invalid int error")
	}

	if v, err := ParseOptionalBool(""); err != nil || v != nil {
		t.Fatalf("empty bool: got %v %v", v, err)
	}
	tru, err := ParseOptionalBool("true")
	if err != nil || tru == nil || !*tru {
		t.Fatalf("parse true: got %v %v", tru, err)
	}
	if _, err := ParseOptionalBool("maybe"); err == nil {
		t.Fatal("expected invalid bool error")
	}
}

func TestListProductsCachesDefaultFirstPage(t *testing.T) {
	t.Parallel()

	repo := &memoryCatalogRepo{
		products: []entity.ProductListItem{{
			ID:          uuid.New(),
			Name:        "Vault Runner Pro",
			Slug:        "vault-runner-pro",
			Description: "Lightweight daily trainer with responsive cushioning for easy miles.",
		}},
	}
	cache := newMemoryCache()
	svc := NewCatalogService(repo, cache, zerolog.Nop())

	query := dto.ListProductsQuery{Page: 1, PageSize: 20, Sort: "newest"}
	first, meta, err := svc.ListProducts(context.Background(), query)
	if err != nil {
		t.Fatalf("list products: %v", err)
	}
	if len(first) != 1 || meta.TotalItems != 1 {
		t.Fatalf("unexpected first page: items=%d meta=%+v", len(first), meta)
	}
	if first[0].Description != "Lightweight daily trainer with responsive cushioning for easy miles." {
		t.Fatalf("description=%q", first[0].Description)
	}
	if _, ok := cache.data[productsFirstPageKey]; !ok {
		t.Fatal("expected first page cache to be populated")
	}

	repo.products = nil
	second, _, err := svc.ListProducts(context.Background(), query)
	if err != nil {
		t.Fatalf("cached list products: %v", err)
	}
	if len(second) != 1 {
		t.Fatal("expected cached products to be returned")
	}
}

func TestProductDetailMapping(t *testing.T) {
	productID := uuid.New()
	override := int64(1_450_000)
	repo := &memoryCatalogRepo{
		details: map[string]*entity.ProductDetail{
			"vault-runner": {
				Product: entity.Product{
					ID:        productID,
					Name:      "Vault Runner",
					Slug:      "vault-runner",
					Brand:     "SneakVault",
					BasePrice: 1_299_000,
					IsActive:  true,
				},
				Category: entity.Category{ID: uuid.New(), Name: "Running", Slug: "running", IsStorefront: true},
				Variants: []entity.ProductVariant{
					{ID: uuid.New(), Size: "42", SKU: "VR-42", Stock: 4},
					{ID: uuid.New(), Size: "43", SKU: "VR-43", PriceOverride: &override, Stock: 0},
				},
				Images: []entity.ProductImage{
					{ID: uuid.New(), ImageURL: "https://example.com/a.jpg", IsPrimary: true},
				},
				MinPrice:   1_299_000,
				MaxPrice:   1_450_000,
				TotalStock: 4,
			},
		},
	}
	svc := NewCatalogService(repo, newMemoryCache(), zerolog.Nop())
	detail, err := svc.GetProductBySlug(context.Background(), "vault-runner")
	if err != nil {
		t.Fatalf("get product: %v", err)
	}
	if len(detail.Variants) != 2 {
		t.Fatalf("expected 2 variants, got %d", len(detail.Variants))
	}
	if detail.Variants[0].Available != true || detail.Variants[1].Available != false {
		t.Fatalf("unexpected availability flags: %+v", detail.Variants)
	}
	if detail.Variants[1].Price != override {
		t.Fatalf("expected override price, got %d", detail.Variants[1].Price)
	}
}
