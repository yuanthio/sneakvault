package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

const (
	// Bump these keys when the cached payload or its visibility rules change.
	categoriesCacheKey   = "catalog:categories:v2"
	brandsCacheKey       = "catalog:brands:v1"
	productsFirstPageKey = "catalog:products:first-page:v3"
	brandPageKeyPrefix   = "catalog:products:first-page:v3:brand:"
	catalogGenerationKey = "catalog:generation"
	catalogCacheTTL      = 5 * time.Minute
	// The generation must outlive any read that started before it was written.
	catalogGenerationTTL   = 24 * time.Hour
	cacheInvalidateTimeout = 2 * time.Second
)

type cachedProductPage struct {
	Items []dto.ProductListItemResponse `json:"items"`
	Meta  response.Meta                 `json:"meta"`
	// Brand pages are not deleted one by one; a stale generation makes them unreadable.
	Brand      string `json:"brand,omitempty"`
	Generation string `json:"generation,omitempty"`
}

// brandPageKey hashes the exact value: folding case here could merge brands the
// database treats as distinct, and raw input never reaches Redis keys or logs.
func brandPageKey(brand string) string {
	sum := sha256.Sum256([]byte(brand))
	return brandPageKeyPrefix + hex.EncodeToString(sum[:])
}

func (s *CatalogService) readProductPage(ctx context.Context, query dto.ListProductsQuery) (cachedProductPage, bool, cacheFill) {
	var page cachedProductPage
	if !isDefaultFirstPage(query) {
		return page, false, cacheFill{}
	}
	if query.Brand == "" {
		hit, fill := s.readCache(ctx, productsFirstPageKey, &page)
		return page, hit, fill
	}
	return s.readBrandPage(ctx, query.Brand)
}

func (s *CatalogService) readBrandPage(ctx context.Context, brand string) (cachedProductPage, bool, cacheFill) {
	key := brandPageKey(brand)
	generation, ok := s.brandPageGeneration(ctx, key)
	if !ok {
		return cachedProductPage{}, false, cacheFill{}
	}
	cached, err := s.cache.Get(ctx, key)
	if err != nil && !errors.Is(err, redis.ErrCacheMiss) {
		s.log.Warn().Err(err).Str("cache_key", key).Msg("catalog cache read failed")
		return cachedProductPage{}, false, cacheFill{}
	}
	var page cachedProductPage
	if err == nil && json.Unmarshal([]byte(cached), &page) == nil &&
		page.Generation == generation && page.Brand == brand {
		return page, true, cacheFill{}
	}
	return cachedProductPage{}, false, cacheFill{key: key, generation: generation, allowed: true}
}

// brandPageGeneration never returns an empty generation, so a lost generation key
// cannot make an older brand page look current again.
func (s *CatalogService) brandPageGeneration(ctx context.Context, key string) (string, bool) {
	generation, err := s.cache.Get(ctx, catalogGenerationKey)
	if err != nil && !errors.Is(err, redis.ErrCacheMiss) {
		s.log.Warn().Err(err).Str("cache_key", key).Msg("catalog cache generation read failed")
		return "", false
	}
	if generation != "" {
		return generation, true
	}
	generation = uuid.NewString()
	stored, err := s.cache.SetIfGeneration(ctx, catalogGenerationKey, "", catalogGenerationKey, generation, catalogGenerationTTL)
	if err != nil {
		s.log.Warn().Err(err).Str("cache_key", key).Msg("catalog cache generation write failed")
		return "", false
	}
	return generation, stored
}

func (s *CatalogService) writeProductPage(ctx context.Context, fill cacheFill, brand string, page cachedProductPage) {
	if !fill.allowed {
		return
	}
	if brand != "" {
		// Caching only stored spellings caps the number of keys at the number of real brands.
		if !hasStoredBrand(page.Items, brand) {
			return
		}
		page.Brand = brand
		page.Generation = fill.generation
	}
	s.writeCache(ctx, fill, page)
}

func hasStoredBrand(items []dto.ProductListItemResponse, brand string) bool {
	for _, item := range items {
		if strings.TrimSpace(item.Brand) == brand {
			return true
		}
	}
	return false
}

// cacheFill carries the generation observed before the database read.
type cacheFill struct {
	key        string
	generation string
	allowed    bool
}

// readCache fills dest on a hit. On a miss it returns the token needed to store fresh data.
func (s *CatalogService) readCache(ctx context.Context, key string, dest any) (bool, cacheFill) {
	cached, err := s.cache.Get(ctx, key)
	if err == nil && cached != "" {
		if unmarshalErr := json.Unmarshal([]byte(cached), dest); unmarshalErr == nil {
			return true, cacheFill{}
		}
	} else if err != nil && !errors.Is(err, redis.ErrCacheMiss) {
		s.log.Warn().Err(err).Str("cache_key", key).Msg("catalog cache read failed")
		return false, cacheFill{}
	}

	generation, err := s.cache.Get(ctx, catalogGenerationKey)
	if err != nil && !errors.Is(err, redis.ErrCacheMiss) {
		s.log.Warn().Err(err).Str("cache_key", key).Msg("catalog cache generation read failed")
		return false, cacheFill{}
	}
	return false, cacheFill{key: key, generation: generation, allowed: true}
}

func (s *CatalogService) writeCache(ctx context.Context, fill cacheFill, value any) {
	if !fill.allowed {
		return
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return
	}
	if _, err := s.cache.SetIfGeneration(ctx, catalogGenerationKey, fill.generation, fill.key, string(payload), catalogCacheTTL); err != nil {
		s.log.Warn().Err(err).Str("cache_key", fill.key).Msg("catalog cache write failed")
	}
}

// invalidateAfterCommit waits for the commit so a reader cannot refill the old stock first.
func (s *CatalogService) invalidateAfterCommit(ctx context.Context) {
	postgres.AfterCommit(ctx, catalogGenerationKey, func() {
		_ = s.InvalidateCatalogCache(ctx)
	})
}

// InvalidateCatalogCache clears cached category, brand, and product list payloads after writes.
func (s *CatalogService) InvalidateCatalogCache(ctx context.Context) error {
	// The write is already committed, so a cancelled request must not leave stale data cached.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cacheInvalidateTimeout)
	defer cancel()
	err := s.cache.InvalidateGeneration(ctx, catalogGenerationKey, uuid.NewString(), catalogGenerationTTL,
		categoriesCacheKey, brandsCacheKey, productsFirstPageKey)
	if err != nil {
		s.log.Error().Err(err).Msg("catalog cache invalidation failed")
	}
	return err
}
