package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type missCache struct{ redis.FencedCacheStore }

func (missCache) Get(context.Context, string) (string, error) { return "", redis.ErrCacheMiss }
func (missCache) SetIfGeneration(context.Context, string, string, string, string, time.Duration) (bool, error) {
	return true, nil
}

type recordingLimiter struct {
	allow bool
	key   string
}

func (l *recordingLimiter) Allow(_ context.Context, key string, _ int, _ time.Duration) (bool, error) {
	l.key = key
	return l.allow, nil
}

type publicRepo struct {
	repository.CatalogRepository
	query  dto.ListProductsQuery
	brands []entity.Brand
	err    error
	calls  int
}

func (r *publicRepo) ListBrands(context.Context, int) ([]entity.Brand, error) {
	r.calls++
	return r.brands, r.err
}

func (r *publicRepo) ListProducts(_ context.Context, query dto.ListProductsQuery) ([]entity.ProductListItem, int64, error) {
	r.calls++
	r.query = query
	return nil, 0, r.err
}

func newPublicRouter(repo *publicRepo, limiter redis.RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	catalog := service.NewCatalogService(repo, missCache{}, zerolog.Nop())
	RegisterRoutes(router.Group("/api/v1"), NewCatalogHandler(catalog), limiter)
	return router
}

func TestListBrandsEndpoint(t *testing.T) {
	repo := &publicRepo{brands: []entity.Brand{{Name: "Vault", ProductCount: 3}}}
	limiter := &recordingLimiter{allow: true}
	router := newPublicRouter(repo, limiter)

	rec := send(t, router, "", http.MethodGet, "/brands", "")
	if want := `{"success":true,"data":[{"name":"Vault","product_count":3}]}`; rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if !strings.HasPrefix(limiter.key, "ratelimit:catalog-brands:") {
		t.Fatalf("limiter key=%q", limiter.key)
	}

	repo.brands = nil
	if rec := send(t, router, "", http.MethodGet, "/brands", ""); rec.Body.String() != `{"success":true,"data":[]}` {
		t.Fatalf("empty body=%s", rec.Body)
	}

	repo.err = apperrors.Internal("failed to list brands", errors.New("secret detail"))
	rec = send(t, router, "", http.MethodGet, "/brands", "")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "secret detail") {
		t.Fatalf("failure status=%d body=%s", rec.Code, rec.Body)
	}

	limiter.allow = false
	calls := repo.calls
	if rec := send(t, router, "", http.MethodGet, "/brands", ""); rec.Code != http.StatusTooManyRequests || repo.calls != calls {
		t.Fatalf("limited status=%d", rec.Code)
	}
}

func TestListProductsSearchAndBrandParams(t *testing.T) {
	repo := &publicRepo{}
	router := newPublicRouter(repo, allowAll{})

	rec := send(t, router, "", http.MethodGet, "/products?q=VR-42&brand=+Dolce+%26+Co+&category=running", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if repo.query.Search != "VR-42" || repo.query.Brand != "Dolce & Co" || repo.query.Category != "running" {
		t.Fatalf("query=%+v", repo.query)
	}
	if rec := send(t, router, "", http.MethodGet, "/products?brand=", ""); rec.Code != http.StatusOK || repo.query.Brand != "" {
		t.Fatalf("blank brand status=%d query=%+v", rec.Code, repo.query)
	}

	repo.calls = 0
	for _, bad := range []string{
		"brand=a&brand=b",
		"brand=%zz",
		"brand=a;b",
		"q=%zz",
		"brand=%00",
		"brand=%ff",
		"brand=" + strings.Repeat("a", entity.MaxBrandRunes+1),
		"q=" + strings.Repeat("a", 101),
	} {
		rec := send(t, router, "", http.MethodGet, "/products?"+bad, "")
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"validation"`) {
			t.Errorf("%s status=%d body=%s", bad, rec.Code, rec.Body)
		}
	}
	if repo.calls != 0 {
		t.Fatalf("invalid params reached the repository %d times", repo.calls)
	}
}
