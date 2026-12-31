package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	minioplatform "github.com/yuanthio/sneakvault/backend/internal/platform/minio"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// AdminCatalogService manages store catalog writes for admin users.
type AdminCatalogService struct {
	repo    repository.CatalogRepository
	cache   catalogCacheInvalidator
	storage minioplatform.ObjectStorage
	log     zerolog.Logger
}

type catalogCacheInvalidator interface {
	InvalidateCatalogCache(ctx context.Context) error
}

func NewAdminCatalogService(
	repo repository.CatalogRepository,
	cache catalogCacheInvalidator,
	storage minioplatform.ObjectStorage,
	log zerolog.Logger,
) *AdminCatalogService {
	return &AdminCatalogService{repo: repo, cache: cache, storage: storage, log: log}
}

// ListCategories returns every category, including those hidden from the storefront.
func (s *AdminCatalogService) ListCategories(ctx context.Context) ([]dto.AdminCategoryResponse, error) {
	categories, err := s.repo.ListAdminCategories(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]dto.AdminCategoryResponse, 0, len(categories))
	for _, category := range categories {
		items = append(items, *categoryResponse(&category))
	}
	return items, nil
}

func (s *AdminCatalogService) CreateCategory(ctx context.Context, req dto.UpsertCategoryRequest) (*dto.AdminCategoryResponse, error) {
	category, err := buildCategory(uuid.Nil, req)
	if err != nil {
		return nil, err
	}
	category.IsStorefront = req.IsStorefront == nil || *req.IsStorefront
	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	return categoryResponse(category), nil
}

func (s *AdminCatalogService) UpdateCategory(ctx context.Context, id uuid.UUID, req dto.UpsertCategoryRequest) (*dto.AdminCategoryResponse, error) {
	if _, err := s.repo.GetCategoryByID(ctx, id); err != nil {
		return nil, err
	}
	category, err := buildCategory(id, req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateCategory(ctx, category, req.IsStorefront); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	return categoryResponse(category), nil
}

func (s *AdminCatalogService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeleteCategory(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *AdminCatalogService) ListProducts(ctx context.Context, query dto.AdminListProductsQuery) ([]dto.AdminProductListItem, response.Meta, error) {
	pagination := response.NormalizePagination(query.Page, query.PageSize)
	query.Page, query.PageSize = pagination.Page, pagination.PageSize
	var err error
	if query.Search, err = normalizeSearch(query.Search); err != nil {
		return nil, response.Meta{}, err
	}
	if query.Category, err = normalizeTextFilter("category", query.Category); err != nil {
		return nil, response.Meta{}, err
	}

	items, total, err := s.repo.ListAdminProducts(ctx, query)
	if err != nil {
		return nil, response.Meta{}, err
	}
	out := make([]dto.AdminProductListItem, 0, len(items))
	for _, item := range items {
		base := toListItemResponse(item)
		out = append(out, dto.AdminProductListItem{ProductListItemResponse: base, IsActive: item.IsActive})
	}
	return out, response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

func (s *AdminCatalogService) GetProduct(ctx context.Context, id uuid.UUID) (*dto.ProductDetailResponse, bool, error) {
	detail, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, false, err
	}
	resp := toDetailResponse(detail)
	return &resp, detail.Product.IsActive, nil
}

func (s *AdminCatalogService) CreateProduct(ctx context.Context, req dto.UpsertProductRequest) (*dto.ProductDetailResponse, error) {
	product, err := s.buildProduct(ctx, uuid.Nil, req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateProduct(ctx, product); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	detail, err := s.repo.GetProductByID(ctx, product.ID)
	if err != nil {
		return nil, err
	}
	resp := toDetailResponse(detail)
	return &resp, nil
}

func (s *AdminCatalogService) UpdateProduct(ctx context.Context, id uuid.UUID, req dto.UpsertProductRequest) (*dto.ProductDetailResponse, error) {
	existing, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	product, err := s.buildProduct(ctx, id, req)
	if err != nil {
		return nil, err
	}
	if req.IsActive == nil {
		product.IsActive = existing.Product.IsActive
	}
	if err := s.repo.UpdateProduct(ctx, product); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	detail, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toDetailResponse(detail)
	return &resp, nil
}

func (s *AdminCatalogService) DeactivateProduct(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeactivateProduct(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *AdminCatalogService) CreateVariant(ctx context.Context, productID uuid.UUID, req dto.UpsertVariantRequest) (*dto.ProductVariantResponse, error) {
	detail, err := s.repo.GetProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	variant, err := buildVariant(uuid.Nil, productID, req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateVariant(ctx, variant); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	return variantResponse(variant, detail.Product.BasePrice), nil
}

func (s *AdminCatalogService) UpdateVariant(ctx context.Context, variantID uuid.UUID, req dto.UpsertVariantRequest) (*dto.ProductVariantResponse, error) {
	existing, err := s.repo.GetVariantByID(ctx, variantID)
	if err != nil {
		return nil, err
	}
	detail, err := s.repo.GetProductByID(ctx, existing.ProductID)
	if err != nil {
		return nil, err
	}
	variant, err := buildVariant(variantID, existing.ProductID, req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateVariant(ctx, variant); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	return variantResponse(variant, detail.Product.BasePrice), nil
}

func (s *AdminCatalogService) UploadProductImage(
	ctx context.Context,
	productID uuid.UUID,
	filename string,
	reader io.Reader,
	size int64,
	isPrimary bool,
) (*dto.ProductImageResponse, error) {
	if _, err := s.repo.GetProductByID(ctx, productID); err != nil {
		return nil, err
	}
	image, err := ValidateProductImage(filename, reader, size)
	if err != nil {
		return nil, err
	}

	objectKey := fmt.Sprintf("products/%s/%s%s", productID.String(), uuid.NewString(), image.Extension)
	url, err := s.storage.PutObject(ctx, objectKey, bytes.NewReader(image.Bytes), int64(len(image.Bytes)), image.ContentType)
	if err != nil {
		return nil, apperrors.Internal("failed to store product image", err)
	}

	record := &entity.ProductImage{
		ID:        uuid.New(),
		ProductID: productID,
		ImageURL:  url,
		IsPrimary: isPrimary,
		SortOrder: 0,
	}
	// Primary uploads clear the previous flag in the same repository transaction.
	if err := s.repo.AddProductImage(ctx, record); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	s.log.Info().Str("product_id", productID.String()).Str("image_id", record.ID.String()).Msg("product image uploaded")
	return &dto.ProductImageResponse{
		ID:        record.ID.String(),
		ImageURL:  record.ImageURL,
		IsPrimary: record.IsPrimary,
		SortOrder: record.SortOrder,
	}, nil
}

func (s *AdminCatalogService) SetPrimaryImage(ctx context.Context, productID, imageID uuid.UUID) (*dto.ProductImageResponse, error) {
	if _, err := s.repo.GetProductByID(ctx, productID); err != nil {
		return nil, err
	}
	image, err := s.repo.GetProductImage(ctx, imageID)
	if err != nil {
		return nil, err
	}
	if image.ProductID != productID {
		return nil, apperrors.NotFound("product image not found")
	}
	if err := s.repo.SetPrimaryImage(ctx, productID, imageID); err != nil {
		return nil, err
	}
	s.invalidate(ctx)
	return &dto.ProductImageResponse{
		ID:        image.ID.String(),
		ImageURL:  image.ImageURL,
		IsPrimary: true,
		SortOrder: image.SortOrder,
	}, nil
}

func (s *AdminCatalogService) DeleteProductImage(ctx context.Context, productID, imageID uuid.UUID) error {
	image, err := s.repo.GetProductImage(ctx, imageID)
	if err != nil {
		return err
	}
	if image.ProductID != productID {
		return apperrors.NotFound("product image not found")
	}
	if err := s.repo.DeleteProductImage(ctx, imageID); err != nil {
		return err
	}
	if s.storage != nil {
		if objectKey, ok := productObjectKeyFromURL(image.ImageURL); ok {
			if err := s.storage.RemoveObject(ctx, objectKey); err != nil {
				s.log.Error().Err(err).Str("image_id", imageID.String()).Msg("failed to delete stored product image")
			}
		}
	}
	s.invalidate(ctx)
	return nil
}

func productObjectKeyFromURL(raw string) (string, bool) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	idx := strings.Index(parsed.Path, "/products/")
	if idx < 0 {
		return "", false
	}
	key := strings.TrimPrefix(parsed.Path[idx:], "/")
	if key == "" || strings.Contains(key, "..") {
		return "", false
	}
	return key, true
}

func (s *AdminCatalogService) invalidate(ctx context.Context) {
	if s.cache == nil {
		return
	}
	_ = s.cache.InvalidateCatalogCache(ctx)
}

func (s *AdminCatalogService) buildProduct(ctx context.Context, id uuid.UUID, req dto.UpsertProductRequest) (*entity.Product, error) {
	name := strings.TrimSpace(req.Name)
	brand, err := normalizeBrand(req.Brand)
	if err != nil {
		return nil, err
	}
	if name == "" || brand == "" {
		return nil, apperrors.Validation("name and brand are required")
	}
	if req.BasePrice < 0 {
		return nil, apperrors.Validation("base_price must be >= 0")
	}
	categoryID, err := uuid.Parse(strings.TrimSpace(req.CategoryID))
	if err != nil {
		return nil, apperrors.Validation("invalid category_id")
	}
	if _, err := s.repo.GetCategoryByID(ctx, categoryID); err != nil {
		return nil, err
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = Slugify(name)
	} else {
		slug = Slugify(slug)
	}
	if slug == "" {
		return nil, apperrors.Validation("product slug is required")
	}
	description, err := normalizeProductDescription(req.Description)
	if err != nil {
		return nil, err
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	return &entity.Product{
		ID:          id,
		CategoryID:  categoryID,
		Name:        name,
		Slug:        slug,
		Brand:       brand,
		Description: description,
		BasePrice:   req.BasePrice,
		IsActive:    isActive,
	}, nil
}

const (
	minProductDescriptionRunes = 20
	maxProductDescriptionRunes = 2000
)

func normalizeProductDescription(raw string) (string, error) {
	description := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(description)
	if length < minProductDescriptionRunes || length > maxProductDescriptionRunes {
		return "", apperrors.Validation("description must be 20 to 2000 characters")
	}
	return description, nil
}

func buildCategory(id uuid.UUID, req dto.UpsertCategoryRequest) (*entity.Category, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apperrors.Validation("category name is required")
	}
	if !isStorableText(name) || !isStorableText(req.Description) {
		return nil, apperrors.Validation("category contains invalid characters")
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = Slugify(name)
	} else {
		slug = Slugify(slug)
	}
	if slug == "" {
		return nil, apperrors.Validation("category slug is required")
	}
	return &entity.Category{
		ID:          id,
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(req.Description),
	}, nil
}

func buildVariant(id, productID uuid.UUID, req dto.UpsertVariantRequest) (*entity.ProductVariant, error) {
	size := strings.TrimSpace(req.Size)
	sku := strings.ToUpper(strings.TrimSpace(req.SKU))
	if size == "" || sku == "" {
		return nil, apperrors.Validation("size and sku are required")
	}
	if req.Stock < 0 {
		return nil, apperrors.Validation("stock must be >= 0")
	}
	if req.PriceOverride != nil && *req.PriceOverride < 0 {
		return nil, apperrors.Validation("price_override must be >= 0")
	}
	return &entity.ProductVariant{
		ID:            id,
		ProductID:     productID,
		Size:          size,
		SKU:           sku,
		PriceOverride: req.PriceOverride,
		Stock:         req.Stock,
	}, nil
}

func categoryResponse(category *entity.Category) *dto.AdminCategoryResponse {
	return &dto.AdminCategoryResponse{
		CategoryResponse: dto.CategoryResponse{
			ID:          category.ID.String(),
			Name:        category.Name,
			Slug:        category.Slug,
			Description: category.Description,
		},
		IsStorefront: category.IsStorefront,
	}
}

func variantResponse(variant *entity.ProductVariant, basePrice int64) *dto.ProductVariantResponse {
	price := variant.EffectivePrice(basePrice)
	return &dto.ProductVariantResponse{
		ID:        variant.ID.String(),
		Size:      variant.Size,
		SKU:       variant.SKU,
		Price:     price,
		Stock:     variant.Stock,
		Available: variant.Stock > 0,
	}
}
