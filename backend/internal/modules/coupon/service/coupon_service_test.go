package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryCouponRepo struct {
	mu          sync.Mutex
	coupons     map[uuid.UUID]*entity.Coupon
	redemptions map[uuid.UUID]*entity.Redemption
}

func newMemoryCouponRepo() *memoryCouponRepo {
	return &memoryCouponRepo{
		coupons:     make(map[uuid.UUID]*entity.Coupon),
		redemptions: make(map[uuid.UUID]*entity.Redemption),
	}
}

func (m *memoryCouponRepo) List(context.Context) ([]entity.Coupon, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]entity.Coupon, 0, len(m.coupons))
	for _, coupon := range m.coupons {
		out = append(out, *coupon)
	}
	return out, nil
}

func (m *memoryCouponRepo) GetByID(_ context.Context, id uuid.UUID) (*entity.Coupon, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	coupon, ok := m.coupons[id]
	if !ok {
		return nil, apperrors.NotFound("coupon not found")
	}
	clone := *coupon
	return &clone, nil
}

func (m *memoryCouponRepo) GetByCode(_ context.Context, code string) (*entity.Coupon, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	normalized := entity.NormalizeCode(code)
	for _, coupon := range m.coupons {
		if entity.NormalizeCode(coupon.Code) == normalized {
			clone := *coupon
			return &clone, nil
		}
	}
	return nil, apperrors.NotFound("coupon not found")
}

func (m *memoryCouponRepo) GetByCodeForUpdate(ctx context.Context, code string) (*entity.Coupon, error) {
	return m.GetByCode(ctx, code)
}

func (m *memoryCouponRepo) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.Coupon, error) {
	return m.GetByID(ctx, id)
}

func (m *memoryCouponRepo) Create(_ context.Context, coupon *entity.Coupon) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if coupon.ID == uuid.Nil {
		coupon.ID = uuid.New()
	}
	for _, existing := range m.coupons {
		if entity.NormalizeCode(existing.Code) == entity.NormalizeCode(coupon.Code) {
			return apperrors.Conflict("coupon code already exists")
		}
	}
	now := time.Now().UTC()
	coupon.CreatedAt = now
	coupon.UpdatedAt = now
	clone := *coupon
	m.coupons[coupon.ID] = &clone
	return nil
}

func (m *memoryCouponRepo) Update(_ context.Context, coupon *entity.Coupon) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.coupons[coupon.ID]; !ok {
		return apperrors.NotFound("coupon not found")
	}
	for id, existing := range m.coupons {
		if id != coupon.ID && entity.NormalizeCode(existing.Code) == entity.NormalizeCode(coupon.Code) {
			return apperrors.Conflict("coupon code already exists")
		}
	}
	coupon.UpdatedAt = time.Now().UTC()
	clone := *coupon
	m.coupons[coupon.ID] = &clone
	return nil
}

func (m *memoryCouponRepo) CountRedemptions(_ context.Context, couponID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total int64
	for _, redemption := range m.redemptions {
		if redemption.CouponID == couponID {
			total++
		}
	}
	return total, nil
}

func (m *memoryCouponRepo) CountUserRedemptions(_ context.Context, couponID, userID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total int64
	for _, redemption := range m.redemptions {
		if redemption.CouponID == couponID && redemption.UserID == userID {
			total++
		}
	}
	return total, nil
}

func (m *memoryCouponRepo) InsertRedemption(_ context.Context, redemption *entity.Redemption) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.redemptions[redemption.OrderID]; exists {
		return apperrors.Conflict("coupon already redeemed for this order")
	}
	if redemption.ID == uuid.Nil {
		redemption.ID = uuid.New()
	}
	clone := *redemption
	m.redemptions[redemption.OrderID] = &clone
	return nil
}

func (m *memoryCouponRepo) FindRedemptionByOrderID(_ context.Context, orderID uuid.UUID) (*entity.Redemption, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	redemption, ok := m.redemptions[orderID]
	if !ok {
		return nil, nil
	}
	clone := *redemption
	return &clone, nil
}

func (m *memoryCouponRepo) DeleteRedemptionByOrderID(_ context.Context, orderID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.redemptions, orderID)
	return nil
}

func newTestCouponService(now time.Time) (*CouponService, *memoryCouponRepo) {
	repo := newMemoryCouponRepo()
	svc := NewCouponService(repo)
	svc.now = func() time.Time { return now }
	return svc, repo
}

func validCouponRequest(code string) dto.UpsertCouponRequest {
	active := true
	return dto.UpsertCouponRequest{
		Code:          code,
		DiscountType:  entity.TypePercent,
		DiscountValue: 10,
		MinSubtotal:   0,
		PerUserLimit:  1,
		StartsAt:      time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndsAt:        time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
		IsActive:      &active,
	}
}

func TestCreateAndListCouponNormalizesCode(t *testing.T) {
	t.Parallel()
	svc, _ := newTestCouponService(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	created, err := svc.Create(context.Background(), validCouponRequest(" save10 "))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Code != "SAVE10" || created.DiscountType != entity.TypePercent {
		t.Fatalf("created=%#v", created)
	}
	items, err := svc.List(context.Background())
	if err != nil || len(items) != 1 {
		t.Fatalf("list=%#v err=%v", items, err)
	}
}

func TestQuotePercentFixedAndMaxDiscount(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestCouponService(now)
	userID := uuid.New()

	if _, err := svc.Create(context.Background(), validCouponRequest("PCT10")); err != nil {
		t.Fatalf("create percent: %v", err)
	}
	percent, err := svc.Quote(context.Background(), userID, "pct10", 200_000)
	if err != nil || percent.DiscountAmount != 20_000 {
		t.Fatalf("percent quote=%#v err=%v", percent, err)
	}

	fixedReq := validCouponRequest("FLAT25")
	fixedReq.DiscountType = entity.TypeFixed
	fixedReq.DiscountValue = 25_000
	if _, err := svc.Create(context.Background(), fixedReq); err != nil {
		t.Fatalf("create fixed: %v", err)
	}
	fixed, err := svc.Quote(context.Background(), userID, "FLAT25", 200_000)
	if err != nil || fixed.DiscountAmount != 25_000 {
		t.Fatalf("fixed quote=%#v err=%v", fixed, err)
	}

	cap := int64(15_000)
	capReq := validCouponRequest("CAP15")
	capReq.DiscountValue = 50
	capReq.MaxDiscount = &cap
	if _, err := svc.Create(context.Background(), capReq); err != nil {
		t.Fatalf("create cap: %v", err)
	}
	capped, err := svc.Quote(context.Background(), userID, "CAP15", 200_000)
	if err != nil || capped.DiscountAmount != 15_000 {
		t.Fatalf("capped quote=%#v err=%v", capped, err)
	}
}

func TestQuoteRejectsExpiredInactiveMinimumAndQuota(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, repo := newTestCouponService(now)
	userID := uuid.New()

	expiredReq := validCouponRequest("OLD")
	expiredReq.EndsAt = time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	expiredReq.StartsAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := svc.Create(context.Background(), expiredReq); err != nil {
		t.Fatalf("create expired: %v", err)
	}
	_, err := svc.Quote(context.Background(), userID, "OLD", 200_000)
	assertValidation(t, err, "coupon cannot be applied")

	inactiveReq := validCouponRequest("OFF")
	inactive := false
	inactiveReq.IsActive = &inactive
	if _, err := svc.Create(context.Background(), inactiveReq); err != nil {
		t.Fatalf("create inactive: %v", err)
	}
	_, err = svc.Quote(context.Background(), userID, "OFF", 200_000)
	assertValidation(t, err, "coupon cannot be applied")

	minReq := validCouponRequest("MIN")
	minReq.MinSubtotal = 300_000
	if _, err := svc.Create(context.Background(), minReq); err != nil {
		t.Fatalf("create min: %v", err)
	}
	_, err = svc.Quote(context.Background(), userID, "MIN", 200_000)
	assertValidation(t, err, "coupon cannot be applied")

	limit := 1
	quotaReq := validCouponRequest("ONCE")
	quotaReq.UsageLimit = &limit
	created, err := svc.Create(context.Background(), quotaReq)
	if err != nil {
		t.Fatalf("create quota: %v", err)
	}
	orderID := uuid.New()
	if _, err := svc.Redeem(context.Background(), userID, orderID, "ONCE", 200_000); err != nil {
		t.Fatalf("redeem: %v", err)
	}
	_, err = svc.Quote(context.Background(), uuid.New(), "ONCE", 200_000)
	assertValidation(t, err, "coupon cannot be applied")
	if count, _ := repo.CountRedemptions(context.Background(), created.ID); count != 1 {
		t.Fatalf("redemptions=%d", count)
	}
}

func TestRedeemAndRestoreUsage(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, repo := newTestCouponService(now)
	userID := uuid.New()
	limit := 1
	req := validCouponRequest("BACK")
	req.UsageLimit = &limit
	created, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	orderID := uuid.New()
	applied, err := svc.Redeem(context.Background(), userID, orderID, "back", 200_000)
	if err != nil || applied.DiscountAmount != 20_000 {
		t.Fatalf("redeem=%#v err=%v", applied, err)
	}
	if _, err := svc.Quote(context.Background(), userID, "BACK", 200_000); err == nil {
		t.Fatal("quota should be exhausted after redeem")
	}

	if err := svc.RestoreOrder(context.Background(), orderID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := svc.RestoreOrder(context.Background(), orderID); err != nil {
		t.Fatalf("idempotent restore: %v", err)
	}
	if count, _ := repo.CountRedemptions(context.Background(), created.ID); count != 0 {
		t.Fatalf("usage was not restored, count=%d", count)
	}
	if _, err := svc.Quote(context.Background(), userID, "BACK", 200_000); err != nil {
		t.Fatalf("quote after restore: %v", err)
	}
}

func TestQuoteDoesNotRedeem(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, repo := newTestCouponService(now)
	created, err := svc.Create(context.Background(), validCouponRequest("HOLD"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Quote(context.Background(), uuid.New(), "HOLD", 150_000); err != nil {
		t.Fatalf("quote: %v", err)
	}
	if count, _ := repo.CountRedemptions(context.Background(), created.ID); count != 0 {
		t.Fatalf("quote must not record usage, count=%d", count)
	}
}

func TestQuoteRejectsPerUserLimitAndNotYetValidWithSameMessage(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestCouponService(now)
	userID := uuid.New()

	futureReq := validCouponRequest("SOON")
	futureReq.StartsAt = time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	futureReq.EndsAt = time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if _, err := svc.Create(context.Background(), futureReq); err != nil {
		t.Fatalf("create future: %v", err)
	}
	_, err := svc.Quote(context.Background(), userID, "SOON", 200_000)
	assertValidation(t, err, "coupon cannot be applied")

	limitReq := validCouponRequest("ONCEUSER")
	limitReq.PerUserLimit = 1
	if _, err := svc.Create(context.Background(), limitReq); err != nil {
		t.Fatalf("create per-user: %v", err)
	}
	if _, err := svc.Redeem(context.Background(), userID, uuid.New(), "ONCEUSER", 200_000); err != nil {
		t.Fatalf("first redeem: %v", err)
	}
	_, err = svc.Quote(context.Background(), userID, "ONCEUSER", 200_000)
	assertValidation(t, err, "coupon cannot be applied")
	if _, err := svc.Quote(context.Background(), uuid.New(), "ONCEUSER", 200_000); err != nil {
		t.Fatalf("other member should still use coupon: %v", err)
	}

	_, err = svc.Quote(context.Background(), userID, "NOPE", 200_000)
	assertValidation(t, err, "coupon cannot be applied")
}

func TestUpdateRequiresActiveFlagAndCanDeactivate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestCouponService(now)
	created, err := svc.Create(context.Background(), validCouponRequest("EDIT"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	req := validCouponRequest("EDIT")
	req.IsActive = nil
	if _, err := svc.Update(context.Background(), created.ID, req); err == nil {
		t.Fatal("expected is_active required")
	}
	inactive := false
	req.IsActive = &inactive
	updated, err := svc.Update(context.Background(), created.ID, req)
	if err != nil || updated.IsActive {
		t.Fatalf("updated=%#v err=%v", updated, err)
	}
}

func assertValidation(t *testing.T, err error, message string) {
	t.Helper()
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation || appErr.Message != message {
		t.Fatalf("expected validation %q, got %#v", message, err)
	}
}
