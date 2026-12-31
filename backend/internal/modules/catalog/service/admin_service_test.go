package service

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	minioplatform "github.com/yuanthio/sneakvault/backend/internal/platform/minio"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

const validProductDescription = "Daily trainer with responsive cushioning for city runs."

type memoryStorage struct {
	removed []string
}

func (s *memoryStorage) EnsureBucket(context.Context) error { return nil }
func (s *memoryStorage) PutObject(_ context.Context, objectKey string, _ io.Reader, _ int64, _ string) (string, error) {
	return "http://localhost:9000/sneakvault-products/" + objectKey, nil
}
func (s *memoryStorage) RemoveObject(_ context.Context, objectKey string) error {
	s.removed = append(s.removed, objectKey)
	return nil
}
func (s *memoryStorage) PresignedGetURL(context.Context, string, time.Duration) (string, error) {
	return "", nil
}
func (s *memoryStorage) PublicURL(objectKey string) string {
	return "http://localhost:9000/sneakvault-products/" + objectKey
}
func (s *memoryStorage) HealthCheck(context.Context) error { return nil }

var _ minioplatform.ObjectStorage = (*memoryStorage)(nil)

func seedAdminProduct(repo *memoryCatalogRepo) (uuid.UUID, uuid.UUID) {
	categoryID := uuid.New()
	productID := uuid.New()
	repo.categories = []entity.Category{{ID: categoryID, Name: "Running", Slug: "running"}}
	repo.details = map[string]*entity.ProductDetail{
		"vault-runner-pro": {
			Product: entity.Product{
				ID:         productID,
				CategoryID: categoryID,
				Name:       "Vault Runner Pro",
				Slug:       "vault-runner-pro",
				Brand:      "SneakVault",
				BasePrice:  1499000,
				IsActive:   true,
			},
		},
	}
	return categoryID, productID
}

func TestSlugify(t *testing.T) {
	t.Parallel()
	if got := Slugify(" Vault Runner Pro "); got != "vault-runner-pro" {
		t.Fatalf("slug=%q", got)
	}
}

func TestValidateProductImageRejectsWrongTypeAndOversize(t *testing.T) {
	t.Parallel()

	if _, err := ValidateProductImage("note.txt", bytes.NewReader([]byte("not-an-image")), 12); err == nil {
		t.Fatal("expected invalid type")
	}

	pngHeader := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	if _, err := ValidateProductImage("shoe.png", bytes.NewReader(pngHeader), int64(maxProductImageBytes+1)); err == nil {
		t.Fatal("expected oversize rejection")
	}

	got, err := ValidateProductImage("shoe.png", bytes.NewReader(pngHeader), int64(len(pngHeader)))
	if err != nil {
		t.Fatalf("valid png: %v", err)
	}
	if got.ContentType != "image/png" {
		t.Fatalf("content type=%s", got.ContentType)
	}
}

func TestAdminCreateCategoryInvalidatesCache(t *testing.T) {
	repo := &memoryCatalogRepo{}
	cache := newMemoryCache()
	cache.data[categoriesCacheKey] = "[]"
	catalog := NewCatalogService(repo, cache, zerolog.Nop())
	admin := NewAdminCatalogService(repo, catalog, nil, zerolog.Nop())

	created, err := admin.CreateCategory(context.Background(), dto.UpsertCategoryRequest{Name: "Trail"})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	if created.Slug != "trail" {
		t.Fatalf("slug=%s", created.Slug)
	}
	if len(cache.data) != 0 {
		t.Fatal("expected cache invalidation")
	}
}

func TestAdminCreateProductRequiresCategory(t *testing.T) {
	repo := &memoryCatalogRepo{categories: []entity.Category{}}
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	_, err := admin.CreateProduct(context.Background(), dto.UpsertProductRequest{
		CategoryID: uuid.NewString(),
		Name:       "Ghost Shoe",
		Brand:      "SneakVault",
		BasePrice:  100000,
	})
	if err == nil {
		t.Fatal("expected missing category")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAdminUpdateCategoryAndRejectMissing(t *testing.T) {
	categoryID := uuid.New()
	repo := &memoryCatalogRepo{categories: []entity.Category{{ID: categoryID, Name: "Trail", Slug: "trail"}}}
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	updated, err := admin.UpdateCategory(context.Background(), categoryID, dto.UpsertCategoryRequest{Name: "Trail Run"})
	if err != nil {
		t.Fatalf("update category: %v", err)
	}
	if updated.Slug != "trail-run" {
		t.Fatalf("slug=%s", updated.Slug)
	}

	_, err = admin.UpdateCategory(context.Background(), uuid.New(), dto.UpsertCategoryRequest{Name: "Missing"})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected missing category, got %v", err)
	}
}

func TestAdminUpdateAndDeactivateProduct(t *testing.T) {
	repo := &memoryCatalogRepo{}
	categoryID, productID := seedAdminProduct(repo)
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	updated, err := admin.UpdateProduct(context.Background(), productID, dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Vault Runner Pro",
		Brand:       "SneakVault",
		Description: validProductDescription,
		BasePrice:   1599000,
	})
	if err != nil {
		t.Fatalf("update product: %v", err)
	}
	if updated.BasePrice != 1599000 {
		t.Fatalf("price=%d", updated.BasePrice)
	}
	if err := admin.DeactivateProduct(context.Background(), productID); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	_, isActive, err := admin.GetProduct(context.Background(), productID)
	if err != nil || isActive {
		t.Fatalf("expected inactive product, active=%v err=%v", isActive, err)
	}
}

func TestAdminVariantCreateUpdateAndRejectNegativeStock(t *testing.T) {
	repo := &memoryCatalogRepo{}
	_, productID := seedAdminProduct(repo)
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	created, err := admin.CreateVariant(context.Background(), productID, dto.UpsertVariantRequest{
		Size:  "42",
		SKU:   "vr-42",
		Stock: 4,
	})
	if err != nil {
		t.Fatalf("create variant: %v", err)
	}
	updated, err := admin.UpdateVariant(context.Background(), uuid.MustParse(created.ID), dto.UpsertVariantRequest{
		Size:  "42",
		SKU:   "vr-42",
		Stock: 1,
	})
	if err != nil || updated.Stock != 1 {
		t.Fatalf("update variant: %#v err=%v", updated, err)
	}
	_, err = admin.UpdateVariant(context.Background(), uuid.MustParse(created.ID), dto.UpsertVariantRequest{
		Size:  "42",
		SKU:   "vr-42",
		Stock: -1,
	})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestAdminUploadAndDeleteProductImage(t *testing.T) {
	repo := &memoryCatalogRepo{}
	_, productID := seedAdminProduct(repo)
	storage := &memoryStorage{}
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), storage, zerolog.Nop())

	pngHeader := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	uploaded, err := admin.UploadProductImage(context.Background(), productID, "shoe.png", bytes.NewReader(pngHeader), int64(len(pngHeader)), true)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if err := admin.DeleteProductImage(context.Background(), productID, uuid.MustParse(uploaded.ID)); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if len(storage.removed) != 1 {
		t.Fatalf("expected silo object removal, got %#v", storage.removed)
	}

	err = admin.DeleteProductImage(context.Background(), productID, uuid.New())
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected missing image, got %v", err)
	}
}

func TestAdminReactivateProductInvalidatesCatalogCache(t *testing.T) {
	repo := &memoryCatalogRepo{}
	categoryID, productID := seedAdminProduct(repo)
	cache := newMemoryCache()
	catalog := NewCatalogService(repo, cache, zerolog.Nop())
	admin := NewAdminCatalogService(repo, catalog, nil, zerolog.Nop())

	if err := admin.DeactivateProduct(context.Background(), productID); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if err := cache.Set(context.Background(), categoriesCacheKey, "[]", time.Minute); err != nil {
		t.Fatalf("seed categories cache: %v", err)
	}
	if err := cache.Set(context.Background(), productsFirstPageKey, "{}", time.Minute); err != nil {
		t.Fatalf("seed products cache: %v", err)
	}

	active := true
	if _, err := admin.UpdateProduct(context.Background(), productID, dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Vault Runner Pro",
		Brand:       "SneakVault",
		Description: validProductDescription,
		BasePrice:   1499000,
		IsActive:    &active,
	}); err != nil {
		t.Fatalf("reactivate: %v", err)
	}
	_, isActive, err := admin.GetProduct(context.Background(), productID)
	if err != nil || !isActive {
		t.Fatalf("expected reactivated product, active=%v err=%v", isActive, err)
	}
	if _, err := cache.Get(context.Background(), categoriesCacheKey); err == nil {
		t.Fatal("expected categories cache invalidation")
	}
	if _, err := cache.Get(context.Background(), productsFirstPageKey); err == nil {
		t.Fatal("expected products cache invalidation")
	}
}

func TestAdminSetPrimaryImageKeepsSinglePrimary(t *testing.T) {
	repo := &memoryCatalogRepo{}
	_, productID := seedAdminProduct(repo)
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	firstID := uuid.New()
	secondID := uuid.New()
	if err := repo.AddProductImage(context.Background(), &entity.ProductImage{
		ID: firstID, ProductID: productID, ImageURL: "http://localhost:9000/a.png", IsPrimary: true,
	}); err != nil {
		t.Fatalf("seed first image: %v", err)
	}
	if err := repo.AddProductImage(context.Background(), &entity.ProductImage{
		ID: secondID, ProductID: productID, ImageURL: "http://localhost:9000/b.png", IsPrimary: false,
	}); err != nil {
		t.Fatalf("seed second image: %v", err)
	}

	updated, err := admin.SetPrimaryImage(context.Background(), productID, secondID)
	if err != nil || !updated.IsPrimary || updated.ID != secondID.String() {
		t.Fatalf("set primary: %#v err=%v", updated, err)
	}
	first, err := repo.GetProductImage(context.Background(), firstID)
	if err != nil || first.IsPrimary {
		t.Fatalf("previous primary should be cleared: %#v err=%v", first, err)
	}
	second, err := repo.GetProductImage(context.Background(), secondID)
	if err != nil || !second.IsPrimary {
		t.Fatalf("new primary missing: %#v err=%v", second, err)
	}

	_, err = admin.SetPrimaryImage(context.Background(), productID, uuid.New())
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected missing image, got %v", err)
	}

	otherProduct := uuid.New()
	_, err = admin.SetPrimaryImage(context.Background(), otherProduct, secondID)
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected foreign product rejection, got %v", err)
	}

	thirdID := uuid.New()
	if err := repo.AddProductImage(context.Background(), &entity.ProductImage{
		ID: thirdID, ProductID: productID, ImageURL: "http://localhost:9000/c.png", IsPrimary: true,
	}); err != nil {
		t.Fatalf("upload replacement primary: %v", err)
	}
	primaryCount := 0
	for _, image := range repo.images {
		if image.ProductID == productID && image.IsPrimary {
			primaryCount++
		}
	}
	if primaryCount != 1 {
		t.Fatalf("expected one primary image, got %d", primaryCount)
	}
	third, err := repo.GetProductImage(context.Background(), thirdID)
	if err != nil || !third.IsPrimary {
		t.Fatalf("replacement primary missing: %#v err=%v", third, err)
	}
}

func TestAdminListProductsIncludesDescription(t *testing.T) {
	description := "Clean low-top silhouette for everyday city wear."
	repo := &memoryCatalogRepo{
		products: []entity.ProductListItem{{
			ID:          uuid.New(),
			Name:        "Court Classic Low",
			Slug:        "court-classic-low",
			Description: description,
			IsActive:    true,
		}},
	}
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	items, meta, err := admin.ListProducts(context.Background(), dto.AdminListProductsQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("list admin products: %v", err)
	}
	if len(items) != 1 || meta.TotalItems != 1 {
		t.Fatalf("unexpected admin list: items=%d meta=%+v", len(items), meta)
	}
	if items[0].Description != description {
		t.Fatalf("description=%q", items[0].Description)
	}
}

func TestAdminProductDescriptionValidation(t *testing.T) {
	repo := &memoryCatalogRepo{}
	categoryID, productID := seedAdminProduct(repo)
	admin := NewAdminCatalogService(repo, NewCatalogService(repo, newMemoryCache(), zerolog.Nop()), nil, zerolog.Nop())

	reject := func(description string) {
		t.Helper()
		_, err := admin.CreateProduct(context.Background(), dto.UpsertProductRequest{
			CategoryID:  categoryID.String(),
			Name:        "Ghost Shoe",
			Brand:       "SneakVault",
			Description: description,
			BasePrice:   100000,
		})
		appErr, ok := apperrors.AsAppError(err)
		if !ok || appErr.Kind != apperrors.KindValidation {
			t.Fatalf("expected validation for %q, got %v", description, err)
		}
	}

	reject("")
	reject("   ")
	reject("too short")
	reject(strings.Repeat("é", 19))
	reject(strings.Repeat("a", 2001))

	created, err := admin.CreateProduct(context.Background(), dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Vault Court",
		Brand:       "SneakVault",
		Description: "  " + validProductDescription + "  ",
		BasePrice:   100000,
	})
	if err != nil {
		t.Fatalf("create with trimmed description: %v", err)
	}
	if created.Description != validProductDescription {
		t.Fatalf("trimmed description=%q", created.Description)
	}

	maxDescription := strings.Repeat("b", 2000)
	if utf8.RuneCountInString(maxDescription) != 2000 {
		t.Fatal("test setup expected 2000 characters")
	}
	updated, err := admin.UpdateProduct(context.Background(), productID, dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Vault Runner Pro",
		Brand:       "SneakVault",
		Description: maxDescription,
		BasePrice:   1499000,
	})
	if err != nil {
		t.Fatalf("update with max description: %v", err)
	}
	if updated.Description != maxDescription {
		t.Fatal("expected max description to be stored")
	}

	_, err = admin.UpdateProduct(context.Background(), productID, dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Vault Runner Pro",
		Brand:       "SneakVault",
		Description: "short",
		BasePrice:   1499000,
	})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected update validation, got %v", err)
	}
	detail, _, err := admin.GetProduct(context.Background(), productID)
	if err != nil {
		t.Fatalf("get product: %v", err)
	}
	if detail.Description != maxDescription {
		t.Fatal("invalid update must not overwrite the stored description")
	}

	unicodeDescription := strings.Repeat("é", 20)
	if _, err := admin.UpdateProduct(context.Background(), productID, dto.UpsertProductRequest{
		CategoryID:  categoryID.String(),
		Name:        "Vault Runner Pro",
		Brand:       "SneakVault",
		Description: unicodeDescription,
		BasePrice:   1499000,
	}); err != nil {
		t.Fatalf("unicode description: %v", err)
	}
}

func TestProductObjectKeyFromURL(t *testing.T) {
	t.Parallel()
	key, ok := productObjectKeyFromURL("http://localhost:9000/sneakvault-products/products/abc/shoe.png")
	if !ok || key != "products/abc/shoe.png" {
		t.Fatalf("key=%q ok=%v", key, ok)
	}
	if _, ok := productObjectKeyFromURL("https://images.unsplash.com/photo-1"); ok {
		t.Fatal("unsplash urls must not map to silo keys")
	}
}
