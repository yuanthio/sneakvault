package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

const testSecret = "phase20-test-jwt-secret-at-least-32chars"

type allowAll struct{}

func (allowAll) Allow(context.Context, string, int, time.Duration) (bool, error) { return true, nil }
func (allowAll) Blacklist(context.Context, string, time.Duration) error          { return nil }
func (allowAll) IsBlacklisted(context.Context, string) (bool, error)             { return false, nil }
func (allowAll) CurrentTokenVersion(context.Context, string) (int, error)        { return 0, nil }

type stubRepo struct {
	repository.CatalogRepository
	category entity.Category
	query    dto.AdminListProductsQuery
	flag     *bool
}

func (r *stubRepo) ListAdminCategories(context.Context) ([]entity.Category, error) {
	return []entity.Category{r.category}, nil
}

func (r *stubRepo) GetCategoryByID(context.Context, uuid.UUID) (*entity.Category, error) {
	clone := r.category
	return &clone, nil
}

func (r *stubRepo) UpdateCategory(_ context.Context, category *entity.Category, flag *bool) error {
	r.flag = flag
	category.IsStorefront = r.category.IsStorefront
	if flag != nil {
		category.IsStorefront = *flag
	}
	return nil
}

func (r *stubRepo) ListAdminProducts(_ context.Context, query dto.AdminListProductsQuery) ([]entity.ProductListItem, int64, error) {
	r.query = query
	return []entity.ProductListItem{{ID: uuid.New(), AvailableSizeCount: 2, LowStockSizeCount: 1}}, 1, nil
}

func newAdminRouter(repo *stubRepo) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	admin := service.NewAdminCatalogService(repo, nil, nil, zerolog.Nop())
	RegisterAdminRoutes(router.Group("/api/v1"), NewAdminCatalogHandler(admin), allowAll{}, testSecret, allowAll{}, allowAll{})
	return router
}

func send(t *testing.T, router *gin.Engine, role, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if role != "" {
		token, _, _, err := middleware.IssueAccessToken(testSecret, uuid.NewString(), role, 0, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAdminCatalogRoutesRequireAdmin(t *testing.T) {
	repo := &stubRepo{category: entity.Category{ID: uuid.New(), Name: "Test", Slug: "test"}}
	router := newAdminRouter(repo)
	routes := [][2]string{
		{http.MethodGet, "/admin/categories"},
		{http.MethodPut, "/admin/categories/" + repo.category.ID.String()},
		{http.MethodGet, "/admin/products?q=a"},
	}
	for _, route := range routes {
		if rec := send(t, router, "", route[0], route[1], "{}"); rec.Code != http.StatusUnauthorized {
			t.Errorf("guest %s status=%d", route[1], rec.Code)
		}
		if rec := send(t, router, "member", route[0], route[1], "{}"); rec.Code != http.StatusForbidden {
			t.Errorf("member %s status=%d", route[1], rec.Code)
		}
	}
}

func TestAdminCategoryEndpoints(t *testing.T) {
	repo := &stubRepo{category: entity.Category{ID: uuid.New(), Name: "Test", Slug: "test"}}
	router := newAdminRouter(repo)

	rec := send(t, router, "admin", http.MethodGet, "/admin/categories", "")
	var list struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || rec.Code != http.StatusOK || len(list.Data) != 1 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if list.Data[0]["slug"] != "test" || list.Data[0]["is_storefront"] != false {
		t.Fatalf("category=%v", list.Data[0])
	}

	path := "/admin/categories/" + repo.category.ID.String()
	if rec := send(t, router, "admin", http.MethodPut, path, `{"name":"Test"}`); rec.Code != http.StatusOK || repo.flag != nil {
		t.Fatalf("omitted flag: status=%d flag=%v", rec.Code, repo.flag)
	}
	if rec := send(t, router, "admin", http.MethodPut, path, `{"name":"Test","is_storefront":true}`); rec.Code != http.StatusOK || repo.flag == nil || !*repo.flag {
		t.Fatalf("explicit flag: status=%d flag=%v", rec.Code, repo.flag)
	}
	if rec := send(t, router, "admin", http.MethodPut, path, `{"name":"Test","is_storefront":"yes"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid flag status=%d", rec.Code)
	}
}

func TestAdminProductListFilters(t *testing.T) {
	repo := &stubRepo{}
	router := newAdminRouter(repo)

	rec := send(t, router, "admin", http.MethodGet, "/admin/products?q=run&category=running&is_active=false&page=2&page_size=5", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"available_size_count":2`) {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	q := repo.query
	if q.Search != "run" || q.Category != "running" || q.IsActive == nil || *q.IsActive || q.Page != 2 || q.PageSize != 5 {
		t.Fatalf("query=%+v", q)
	}

	if rec := send(t, router, "admin", http.MethodGet, "/admin/products", ""); rec.Code != http.StatusOK || repo.query.IsActive != nil {
		t.Fatalf("unfiltered status=%d query=%+v", rec.Code, repo.query)
	}
	for _, bad := range []string{"is_active=maybe", "q=" + strings.Repeat("a", 101), "q=%00"} {
		if rec := send(t, router, "admin", http.MethodGet, "/admin/products?"+bad, ""); rec.Code != http.StatusBadRequest {
			t.Errorf("%s status=%d", bad, rec.Code)
		}
	}
}
