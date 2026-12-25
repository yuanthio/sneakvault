package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/repository"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// CouponService manages admin coupons and checkout redemption.
type CouponService struct {
	repo repository.CouponRepository
	now  func() time.Time
}

func NewCouponService(repo repository.CouponRepository) *CouponService {
	return &CouponService{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *CouponService) List(ctx context.Context) ([]dto.CouponResponse, error) {
	coupons, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CouponResponse, 0, len(coupons))
	for _, coupon := range coupons {
		out = append(out, dto.ToCouponResponse(coupon))
	}
	return out, nil
}

func (s *CouponService) Create(ctx context.Context, req dto.UpsertCouponRequest) (*dto.CouponResponse, error) {
	coupon, err := normalizeCouponInput(req, true)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, coupon); err != nil {
		return nil, err
	}
	resp := dto.ToCouponResponse(*coupon)
	return &resp, nil
}

func (s *CouponService) Update(ctx context.Context, id uuid.UUID, req dto.UpsertCouponRequest) (*dto.CouponResponse, error) {
	if id == uuid.Nil {
		return nil, apperrors.Validation("coupon id is required")
	}
	if req.IsActive == nil {
		return nil, apperrors.Validation("is_active is required")
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	coupon, err := normalizeCouponInput(req, false)
	if err != nil {
		return nil, err
	}
	coupon.ID = existing.ID
	coupon.CreatedAt = existing.CreatedAt
	if err := s.repo.Update(ctx, coupon); err != nil {
		return nil, err
	}
	resp := dto.ToCouponResponse(*coupon)
	return &resp, nil
}

// Quote validates a coupon without consuming quota.
func (s *CouponService) Quote(ctx context.Context, userID uuid.UUID, code string, itemsSubtotal int64) (entity.AppliedCoupon, error) {
	coupon, err := s.lookup(ctx, code, false)
	if err != nil {
		return entity.AppliedCoupon{}, err
	}
	return s.evaluate(ctx, coupon, userID, itemsSubtotal)
}

// Redeem locks the coupon row, revalidates quota, and records usage for the order.
func (s *CouponService) Redeem(ctx context.Context, userID, orderID uuid.UUID, code string, itemsSubtotal int64) (entity.AppliedCoupon, error) {
	if orderID == uuid.Nil {
		return entity.AppliedCoupon{}, apperrors.Validation("order id is required")
	}
	coupon, err := s.lookup(ctx, code, true)
	if err != nil {
		return entity.AppliedCoupon{}, err
	}
	applied, err := s.evaluate(ctx, coupon, userID, itemsSubtotal)
	if err != nil {
		return entity.AppliedCoupon{}, err
	}
	if err := s.repo.InsertRedemption(ctx, &entity.Redemption{
		CouponID: coupon.ID,
		UserID:   userID,
		OrderID:  orderID,
	}); err != nil {
		return entity.AppliedCoupon{}, err
	}
	return applied, nil
}

// RestoreOrder deletes the redemption for an order. Missing rows are a no-op.
func (s *CouponService) RestoreOrder(ctx context.Context, orderID uuid.UUID) error {
	if orderID == uuid.Nil {
		return apperrors.Validation("order id is required")
	}
	redemption, err := s.repo.FindRedemptionByOrderID(ctx, orderID)
	if err != nil {
		return err
	}
	if redemption == nil {
		return nil
	}
	// Lock the coupon so a concurrent checkout cannot count this redemption after it is restored.
	if _, err := s.repo.GetByIDForUpdate(ctx, redemption.CouponID); err != nil {
		return err
	}
	return s.repo.DeleteRedemptionByOrderID(ctx, orderID)
}

func couponRejected() error {
	// Same response for unknown, inactive, expired, and exhausted codes so quote cannot enumerate coupons.
	return apperrors.Validation("coupon cannot be applied")
}

func (s *CouponService) lookup(ctx context.Context, code string, lock bool) (*entity.Coupon, error) {
	normalized := entity.NormalizeCode(code)
	if !entity.ValidCode(normalized) {
		return nil, couponRejected()
	}
	var (
		coupon *entity.Coupon
		err    error
	)
	if lock {
		coupon, err = s.repo.GetByCodeForUpdate(ctx, normalized)
	} else {
		coupon, err = s.repo.GetByCode(ctx, normalized)
	}
	if err != nil {
		if appErr, ok := apperrors.AsAppError(err); ok && appErr.Kind == apperrors.KindNotFound {
			return nil, couponRejected()
		}
		return nil, err
	}
	return coupon, nil
}

func (s *CouponService) evaluate(ctx context.Context, coupon *entity.Coupon, userID uuid.UUID, itemsSubtotal int64) (entity.AppliedCoupon, error) {
	now := s.now()
	if !coupon.IsActive {
		return entity.AppliedCoupon{}, couponRejected()
	}
	if now.Before(coupon.StartsAt) {
		return entity.AppliedCoupon{}, couponRejected()
	}
	if now.After(coupon.EndsAt) {
		return entity.AppliedCoupon{}, couponRejected()
	}
	if itemsSubtotal < coupon.MinSubtotal {
		return entity.AppliedCoupon{}, couponRejected()
	}

	used, err := s.repo.CountRedemptions(ctx, coupon.ID)
	if err != nil {
		return entity.AppliedCoupon{}, err
	}
	if coupon.UsageLimit != nil && used >= int64(*coupon.UsageLimit) {
		return entity.AppliedCoupon{}, couponRejected()
	}
	userUsed, err := s.repo.CountUserRedemptions(ctx, coupon.ID, userID)
	if err != nil {
		return entity.AppliedCoupon{}, err
	}
	if userUsed >= int64(coupon.PerUserLimit) {
		return entity.AppliedCoupon{}, couponRejected()
	}

	discount, ok := entity.DiscountAmount(*coupon, itemsSubtotal)
	if !ok {
		return entity.AppliedCoupon{}, couponRejected()
	}
	return entity.AppliedCoupon{
		CouponID:       coupon.ID,
		Code:           coupon.Code,
		DiscountAmount: discount,
	}, nil
}

func normalizeCouponInput(req dto.UpsertCouponRequest, creating bool) (*entity.Coupon, error) {
	code := entity.NormalizeCode(req.Code)
	if !entity.ValidCode(code) {
		return nil, apperrors.Validation("coupon code is invalid")
	}
	discountType := strings.ToUpper(strings.TrimSpace(req.DiscountType))
	if !entity.ValidDiscountType(discountType) {
		return nil, apperrors.Validation("discount_type must be PERCENT or FIXED")
	}
	if req.DiscountValue <= 0 || req.DiscountValue > entity.MaxMoney {
		return nil, apperrors.Validation("discount_value is invalid")
	}
	if discountType == entity.TypePercent && req.DiscountValue > 100 {
		return nil, apperrors.Validation("percent discount_value must be between 1 and 100")
	}
	if req.MinSubtotal < 0 || req.MinSubtotal > entity.MaxMoney {
		return nil, apperrors.Validation("min_subtotal is invalid")
	}
	if req.MaxDiscount != nil && (*req.MaxDiscount <= 0 || *req.MaxDiscount > entity.MaxMoney) {
		return nil, apperrors.Validation("max_discount is invalid")
	}
	if req.UsageLimit != nil && (*req.UsageLimit < 1 || *req.UsageLimit > entity.MaxUsageLimit) {
		return nil, apperrors.Validation("usage_limit is invalid")
	}
	if req.PerUserLimit < 1 || req.PerUserLimit > entity.MaxPerUserLimit {
		return nil, apperrors.Validation("per_user_limit is invalid")
	}
	startsAt := req.StartsAt.UTC()
	endsAt := req.EndsAt.UTC()
	if startsAt.IsZero() || endsAt.IsZero() || !endsAt.After(startsAt) {
		return nil, apperrors.Validation("coupon validity window is invalid")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	} else if !creating {
		return nil, apperrors.Validation("is_active is required")
	}

	return &entity.Coupon{
		Code:          code,
		DiscountType:  discountType,
		DiscountValue: req.DiscountValue,
		MinSubtotal:   req.MinSubtotal,
		MaxDiscount:   req.MaxDiscount,
		UsageLimit:    req.UsageLimit,
		PerUserLimit:  req.PerUserLimit,
		StartsAt:      startsAt,
		EndsAt:        endsAt,
		IsActive:      isActive,
	}, nil
}
