package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// CatalogService serves public catalog reads with Redis caching and stock contracts.
type CatalogService struct {
	repo  repository.CatalogRepository
	cache redis.FencedCacheStore
	log   zerolog.Logger
}

func NewCatalogService(repo repository.CatalogRepository, cache redis.FencedCacheStore, log zerolog.Logger) *CatalogService {
	return &CatalogService{repo: repo, cache: cache, log: log}
}

// Ensure CatalogService satisfies cross-module contracts.
var (
	_ contracts.VariantReader   = (*CatalogService)(nil)
	_ contracts.StockReserver   = (*CatalogService)(nil)
	_ contracts.InventoryReader = (*CatalogService)(nil)
)

func (s *CatalogService) ListCategories(ctx context.Context) ([]dto.CategoryResponse, error) {
	var cached []dto.CategoryResponse
	hit, fill := s.readCache(ctx, categoriesCacheKey, &cached)
	if hit {
		return cached, nil
	}

	categories, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]dto.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		if !category.IsStorefront {
			continue
		}
		items = append(items, dto.CategoryResponse{
			ID:          category.ID.String(),
			Name:        category.Name,
			Slug:        category.Slug,
			Description: category.Description,
		})
	}

	s.writeCache(ctx, fill, items)
	return items, nil
}

// catalogReadTimeout bounds public list reads, including uncached substring searches.
const catalogReadTimeout = 5 * time.Second

// ListBrands returns the brand filter options found on active storefront products.
func (s *CatalogService) ListBrands(ctx context.Context) ([]dto.BrandResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, catalogReadTimeout)
	defer cancel()

	var cached []dto.BrandResponse
	hit, fill := s.readCache(ctx, brandsCacheKey, &cached)
	if hit && cached != nil {
		return cached, nil
	}

	brands, err := s.repo.ListBrands(ctx, entity.MaxListedBrands)
	if err != nil {
		return nil, err
	}
	items := make([]dto.BrandResponse, 0, len(brands))
	for _, brand := range brands {
		items = append(items, dto.BrandResponse{Name: brand.Name, ProductCount: brand.ProductCount})
	}

	s.writeCache(ctx, fill, items)
	return items, nil
}

func (s *CatalogService) ListProducts(
	ctx context.Context,
	query dto.ListProductsQuery,
) ([]dto.ProductListItemResponse, response.Meta, error) {
	query, err := normalizeListQuery(query)
	if err != nil {
		return nil, response.Meta{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, catalogReadTimeout)
	defer cancel()

	envelope, hit, fill := s.readProductPage(ctx, query)
	if hit {
		return envelope.Items, envelope.Meta, nil
	}

	items, total, err := s.repo.ListProducts(ctx, query)
	if err != nil {
		return nil, response.Meta{}, err
	}

	out := make([]dto.ProductListItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toListItemResponse(item))
	}
	meta := response.BuildMeta(query.Page, query.PageSize, total)

	s.writeProductPage(ctx, fill, query.Brand, cachedProductPage{Items: out, Meta: meta})
	return out, meta, nil
}

func (s *CatalogService) GetProductBySlug(ctx context.Context, slug string) (*dto.ProductDetailResponse, error) {
	if !isStorableText(slug) {
		return nil, apperrors.NotFound("product not found")
	}
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return nil, apperrors.Validation("product slug is required")
	}
	detail, err := s.repo.GetProductBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if !detail.IsOnStorefront() {
		return nil, apperrors.NotFound("product not found")
	}
	resp := toDetailResponse(detail)
	return &resp, nil
}

func (s *CatalogService) GetVariantByID(ctx context.Context, variantID uuid.UUID) (*entity.ProductVariant, error) {
	return s.repo.GetVariantByID(ctx, variantID)
}

func (s *CatalogService) CountProducts(ctx context.Context) (int64, error) {
	return s.repo.CountProducts(ctx)
}

func (s *CatalogService) ListLowStockVariants(ctx context.Context, maxStock int) ([]contracts.LowStockVariant, error) {
	if maxStock < 0 {
		return nil, apperrors.Validation("max stock must be >= 0")
	}
	return s.repo.ListLowStockVariants(ctx, maxStock)
}

func (s *CatalogService) GetVariantSellable(ctx context.Context, variantID uuid.UUID) (*contracts.SellableVariant, error) {
	return s.repo.GetVariantSellable(ctx, variantID)
}

func (s *CatalogService) ReserveStock(ctx context.Context, variantID uuid.UUID, quantity int) error {
	if err := s.repo.ReserveStock(ctx, variantID, quantity); err != nil {
		return err
	}
	s.invalidateAfterCommit(ctx)
	return nil
}

func (s *CatalogService) ReleaseStock(ctx context.Context, variantID uuid.UUID, quantity int) error {
	if err := s.repo.ReleaseStock(ctx, variantID, quantity); err != nil {
		return err
	}
	s.invalidateAfterCommit(ctx)
	return nil
}

func normalizeListQuery(query dto.ListProductsQuery) (dto.ListProductsQuery, error) {
	pagination := response.NormalizePagination(query.Page, query.PageSize)
	query.Page = pagination.Page
	query.PageSize = pagination.PageSize
	var err error
	if query.Search, err = normalizeSearch(query.Search); err != nil {
		return query, err
	}
	if query.Category, err = normalizeTextFilter("category", query.Category); err != nil {
		return query, err
	}
	if query.Brand, err = normalizeBrand(query.Brand); err != nil {
		return query, err
	}
	if query.Size, err = normalizeTextFilter("size", query.Size); err != nil {
		return query, err
	}
	query.Sort = strings.ToLower(strings.TrimSpace(query.Sort))
	if query.Sort == "" {
		query.Sort = "newest"
	}
	return query, nil
}

// isDefaultFirstPage compares the whole query so a filter added later bypasses
// the cache by default. Brand is exempt because it selects its own cache key.
func isDefaultFirstPage(query dto.ListProductsQuery) bool {
	return query == dto.ListProductsQuery{Page: 1, PageSize: 20, Sort: "newest", Brand: query.Brand}
}

func toListItemResponse(item entity.ProductListItem) dto.ProductListItemResponse {
	return dto.ProductListItemResponse{
		ID:                 item.ID.String(),
		CategoryID:         item.CategoryID.String(),
		CategorySlug:       item.CategorySlug,
		CategoryName:       item.CategoryName,
		Name:               item.Name,
		Slug:               item.Slug,
		Brand:              item.Brand,
		Description:        item.Description,
		BasePrice:          item.BasePrice,
		MinPrice:           item.MinPrice,
		MaxPrice:           item.MaxPrice,
		TotalStock:         item.TotalStock,
		AvailableSizeCount: item.AvailableSizeCount,
		LowStockSizeCount:  item.LowStockSizeCount,
		PrimaryImage:       item.PrimaryImage,
		CreatedAt:          item.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func toDetailResponse(detail *entity.ProductDetail) dto.ProductDetailResponse {
	images := make([]dto.ProductImageResponse, 0, len(detail.Images))
	for _, image := range detail.Images {
		images = append(images, dto.ProductImageResponse{
			ID:        image.ID.String(),
			ImageURL:  image.ImageURL,
			IsPrimary: image.IsPrimary,
			SortOrder: image.SortOrder,
		})
	}
	variants := make([]dto.ProductVariantResponse, 0, len(detail.Variants))
	for _, variant := range detail.Variants {
		price := variant.EffectivePrice(detail.Product.BasePrice)
		variants = append(variants, dto.ProductVariantResponse{
			ID:        variant.ID.String(),
			Size:      variant.Size,
			SKU:       variant.SKU,
			Price:     price,
			Stock:     variant.Stock,
			Available: variant.Stock > 0,
		})
	}
	return dto.ProductDetailResponse{
		ID:           detail.Product.ID.String(),
		CategoryID:   detail.Category.ID.String(),
		CategorySlug: detail.Category.Slug,
		CategoryName: detail.Category.Name,
		Name:         detail.Product.Name,
		Slug:         detail.Product.Slug,
		Brand:        detail.Product.Brand,
		Description:  detail.Product.Description,
		BasePrice:    detail.Product.BasePrice,
		MinPrice:     detail.MinPrice,
		MaxPrice:     detail.MaxPrice,
		TotalStock:   detail.TotalStock,
		Images:       images,
		Variants:     variants,
		CreatedAt:    detail.Product.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    detail.Product.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// ParseOptionalInt64 parses an optional int64 query value.
func ParseOptionalInt64(raw string) (*int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, apperrors.Validation("invalid integer query parameter")
	}
	return &value, nil
}

// ParseOptionalBool parses an optional bool query value.
func ParseOptionalBool(raw string) (*bool, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return nil, nil
	}
	switch raw {
	case "1", "true", "yes":
		v := true
		return &v, nil
	case "0", "false", "no":
		v := false
		return &v, nil
	default:
		return nil, apperrors.Validation("invalid boolean query parameter")
	}
}
