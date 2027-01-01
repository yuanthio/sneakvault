package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

func TestAdminReportsRejectGuestAndMember(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := "phase18-test-jwt-secret-at-least-32chars"
	memberID := uuid.NewString()
	adminID := uuid.NewString()
	orders := &reportMemoryOrders{}
	svc := service.NewOrderService(orders, nil, nil, nil, nil, nil, nil, nil, nil, zerolog.Nop())

	router := gin.New()
	v1 := router.Group("/api/v1")
	RegisterRoutes(
		v1,
		NewOrderHandler(svc),
		NewShippingHandler(svc, nil),
		NewReturnHandler(nil),
		allowLimiter{},
		secret,
		openBlacklist{},
		staticVersions{versions: map[string]int{memberID: 0, adminID: 0}},
	)

	guest := httptest.NewRecorder()
	router.ServeHTTP(guest, httptest.NewRequest(http.MethodGet, "/api/v1/admin/reports?start_date=2026-12-25&end_date=2026-12-25", nil))
	if guest.Code != http.StatusUnauthorized {
		t.Fatalf("guest status=%d body=%s", guest.Code, guest.Body.String())
	}

	memberToken, _, _, err := middleware.IssueAccessToken(secret, memberID, "member", 0, time.Hour)
	if err != nil {
		t.Fatalf("member token: %v", err)
	}
	memberReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/reports?start_date=2026-12-25&end_date=2026-12-25", nil)
	memberReq.Header.Set("Authorization", "Bearer "+memberToken)
	member := httptest.NewRecorder()
	router.ServeHTTP(member, memberReq)
	if member.Code != http.StatusForbidden {
		t.Fatalf("member status=%d body=%s", member.Code, member.Body.String())
	}

	adminToken, _, _, err := middleware.IssueAccessToken(secret, adminID, "admin", 0, time.Hour)
	if err != nil {
		t.Fatalf("admin token: %v", err)
	}
	adminReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/reports?start_date=2026-12-25&end_date=2026-12-25", nil)
	adminReq.Header.Set("Authorization", "Bearer "+adminToken)
	admin := httptest.NewRecorder()
	router.ServeHTTP(admin, adminReq)
	if admin.Code != http.StatusOK {
		t.Fatalf("admin status=%d body=%s", admin.Code, admin.Body.String())
	}
}

type allowLimiter struct{}

func (allowLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return true, nil
}

type openBlacklist struct{}

func (openBlacklist) Blacklist(context.Context, string, time.Duration) error { return nil }
func (openBlacklist) IsBlacklisted(context.Context, string) (bool, error)    { return false, nil }

type staticVersions struct {
	versions map[string]int
}

func (s staticVersions) CurrentTokenVersion(_ context.Context, userID string) (int, error) {
	return s.versions[userID], nil
}

type reportMemoryOrders struct{}

func (reportMemoryOrders) Create(context.Context, *entity.Order) error { return nil }
func (reportMemoryOrders) UpdateSnapDetails(context.Context, uuid.UUID, string, string) error {
	return nil
}
func (reportMemoryOrders) UpdateStatus(context.Context, uuid.UUID, entity.Status) error { return nil }
func (reportMemoryOrders) UpdatePaymentOutcome(context.Context, uuid.UUID, entity.Status, string, *time.Time) error {
	return nil
}
func (reportMemoryOrders) UpdateFulfillment(context.Context, uuid.UUID, entity.Status, string, *time.Time, *time.Time) error {
	return nil
}
func (reportMemoryOrders) GetByID(context.Context, uuid.UUID) (*entity.Order, error) {
	return nil, nil
}
func (reportMemoryOrders) GetByOrderNumber(context.Context, string) (*entity.Order, error) {
	return nil, nil
}
func (reportMemoryOrders) GetByOrderNumberForUpdate(context.Context, string) (*entity.Order, error) {
	return nil, nil
}
func (reportMemoryOrders) ListByUserID(context.Context, uuid.UUID, int, int) ([]entity.Order, int64, error) {
	return nil, 0, nil
}
func (reportMemoryOrders) ListRecentNotifiable(context.Context, uuid.UUID, int) ([]entity.Order, error) {
	return nil, nil
}
func (reportMemoryOrders) ListPendingOrders(context.Context, repository.PendingReconcileCursor, int) ([]repository.PendingOrder, error) {
	return nil, nil
}
func (reportMemoryOrders) ListAll(context.Context, repository.AdminOrderFilter, int, int) ([]entity.Order, int64, error) {
	return nil, 0, nil
}
func (reportMemoryOrders) CountByStatus(context.Context) (map[entity.Status]int64, error) {
	return map[entity.Status]int64{}, nil
}
func (reportMemoryOrders) ReportSales(context.Context, time.Time, time.Time, []string, int) (*repository.SalesReport, error) {
	return &repository.SalesReport{
		TopProducts:  []repository.ProductSale{},
		SoldOutSizes: []repository.SoldOutSize{},
	}, nil
}
