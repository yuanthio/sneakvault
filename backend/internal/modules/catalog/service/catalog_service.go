package service

import (
	"context"
	"encoding/json"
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

const (
	categoriesCacheKey = "catalog:categories"
	// Bump the key when the cached list payload changes so stale rows are ignored.
	productsFirstPageKey       = "catalog:products:first-page:v2"
	legacyProductsFirstPageKey = "catalog:products:first-page"
	catalogCacheTTL            = 5 * time.Minute
)

// CatalogService serves public catalog reads with Redis caching and stock contracts.
type CatalogService struct {
	repo  repository.CatalogRepository
	cache redis.CacheStore
	log   zerolog.Logger
}

func NewCatalogService(repo repository.CatalogRepository, cache redis.CacheStore, log zerolog.Logger) *CatalogService {
	return &CatalogService{repo: repo, cache: cache, log: log}
}

// Ensure CatalogService satisfies cross-module contracts.
var (
	_ contracts.VariantReader   = (*CatalogService)(nil)
	_ contracts.StockReserver   = (*CatalogService)(nil)
	_ contracts.InventoryReader = (*CatalogService)(nil)
)

func (s *CatalogService) ListCategories(ctx context.Context) ([]dto.CategoryResponse, error) {
	if cached, err := s.cache.Get(ctx, categoriesCacheKey); err == nil && cached != "" {
		var items []dto.CategoryResponse
		if unmarshalErr := json.Unmarshal([]byte(cached), &items); unmarshalErr == nil {
			return items, nil
		}
	} else if err != nil && err != redis.ErrCacheMiss {
		s.log.Warn().Err(err).Msg("categories cache read failed")
	}

	categories, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]dto.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		items = append(items, dto.CategoryResponse{
			ID:          category.ID.String(),
			Name:        category.Name,
			Slug:        category.Slug,
			Description: category.Description,
		})
	}

	if payload, marshalErr := json.Marshal(items); marshalErr == nil {
		if setErr := s.cache.Set(ctx, categoriesCacheKey, string(payload), catalogCacheTTL); setErr != nil {
			s.log.Warn().Err(setErr).Msg("categories cache write failed")
		}
	}
	return items, nil
}

func (s *CatalogService) ListProducts(
	ctx context.Context,
	query dto.ListProductsQuery,
) ([]dto.ProductListItemResponse, response.Meta, error) {
	query = normalizeListQuery(query)
	useCache := isDefaultFirstPage(query)

	if useCache {
		if cached, err := s.cache.Get(ctx, productsFirstPageKey); err == nil && cached != "" {
			var envelope cachedProductPage
			if unmarshalErr := json.Unmarshal([]byte(cached), &envelope); unmarshalErr == nil {
				return envelope.Items, envelope.Meta, nil
			}
		} else if err != nil && err != redis.ErrCacheMiss {
			s.log.Warn().Err(err).Msg("products cache read failed")
		}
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

	if useCache {
		envelope := cachedProductPage{Items: out, Meta: meta}
		if payload, marshalErr := json.Marshal(envelope); marshalErr == nil {
			if setErr := s.cache.Set(ctx, productsFirstPageKey, string(payload), catalogCacheTTL); setErr != nil {
				s.log.Warn().Err(setErr).Msg("products cache write failed")
			}
		}
	}
	return out, meta, nil
}

func (s *CatalogService) GetProductBySlug(ctx context.Context, slug string) (*dto.ProductDetailResponse, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return nil, apperrors.Validation("product slug is required")
	}
	detail, err := s.repo.GetProductBySlug(ctx, slug)
	if err != nil {
		return nil, err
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
	_ = s.InvalidateCatalogCache(ctx)
	return nil
}

func (s *CatalogService) ReleaseStock(ctx context.Context, variantID uuid.UUID, quantity int) error {
	if err := s.repo.ReleaseStock(ctx, variantID, quantity); err != nil {
		return err
	}
	_ = s.InvalidateCatalogCache(ctx)
	return nil
}

// InvalidateCatalogCache clears cached category/product list payloads after writes.
func (s *CatalogService) InvalidateCatalogCache(ctx context.Context) error {
	return s.cache.Delete(ctx, categoriesCacheKey, productsFirstPageKey, legacyProductsFirstPageKey)
}

type cachedProductPage struct {
	Items []dto.ProductListItemResponse `json:"items"`
	Meta  response.Meta                 `json:"meta"`
}

func normalizeListQuery(query dto.ListProductsQuery) dto.ListProductsQuery {
	pagination := response.NormalizePagination(query.Page, query.PageSize)
	query.Page = pagination.Page
	query.PageSize = pagination.PageSize
	query.Search = strings.TrimSpace(query.Search)
	query.Category = strings.TrimSpace(query.Category)
	query.Size = strings.TrimSpace(query.Size)
	query.Sort = strings.ToLower(strings.TrimSpace(query.Sort))
	if query.Sort == "" {
		query.Sort = "newest"
	}
	return query
}

func isDefaultFirstPage(query dto.ListProductsQuery) bool {
	return query.Page == 1 &&
		query.PageSize == 20 &&
		query.Search == "" &&
		query.Category == "" &&
		query.Size == "" &&
		query.MinPrice == nil &&
		query.MaxPrice == nil &&
		query.InStock == nil &&
		query.Sort == "newest"
}

func toListItemResponse(item entity.ProductListItem) dto.ProductListItemResponse {
	return dto.ProductListItemResponse{
		ID:           item.ID.String(),
		CategoryID:   item.CategoryID.String(),
		CategorySlug: item.CategorySlug,
		CategoryName: item.CategoryName,
		Name:         item.Name,
		Slug:         item.Slug,
		Brand:        item.Brand,
		Description:  item.Description,
		BasePrice:    item.BasePrice,
		MinPrice:     item.MinPrice,
		MaxPrice:     item.MaxPrice,
		TotalStock:   item.TotalStock,
		PrimaryImage: item.PrimaryImage,
		CreatedAt:    item.CreatedAt.UTC().Format(time.RFC3339),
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
