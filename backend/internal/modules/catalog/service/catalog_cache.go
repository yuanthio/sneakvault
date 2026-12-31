package service

import (
	"context"
	"encoding/json"
	"errors"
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
	productsFirstPageKey = "catalog:products:first-page:v3"
	catalogGenerationKey = "catalog:generation"
	catalogCacheTTL      = 5 * time.Minute
	// The generation must outlive any read that started before it was written.
	catalogGenerationTTL   = 24 * time.Hour
	cacheInvalidateTimeout = 2 * time.Second
)

type cachedProductPage struct {
	Items []dto.ProductListItemResponse `json:"items"`
	Meta  response.Meta                 `json:"meta"`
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

// InvalidateCatalogCache clears cached category/product list payloads after writes.
func (s *CatalogService) InvalidateCatalogCache(ctx context.Context) error {
	// The write is already committed, so a cancelled request must not leave stale data cached.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cacheInvalidateTimeout)
	defer cancel()
	err := s.cache.InvalidateGeneration(ctx, catalogGenerationKey, uuid.NewString(), catalogGenerationTTL,
		categoriesCacheKey, productsFirstPageKey)
	if err != nil {
		s.log.Error().Err(err).Msg("catalog cache invalidation failed")
	}
	return err
}
