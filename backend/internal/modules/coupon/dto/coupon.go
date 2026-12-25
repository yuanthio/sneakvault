package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/entity"
)

// UpsertCouponRequest is the admin payload for creating or updating a coupon.
type UpsertCouponRequest struct {
	Code          string    `json:"code" binding:"required"`
	DiscountType  string    `json:"discount_type" binding:"required"`
	DiscountValue int64     `json:"discount_value" binding:"required"`
	MinSubtotal   int64     `json:"min_subtotal"`
	MaxDiscount   *int64    `json:"max_discount"`
	UsageLimit    *int      `json:"usage_limit"`
	PerUserLimit  int       `json:"per_user_limit" binding:"required"`
	StartsAt      time.Time `json:"starts_at" binding:"required"`
	EndsAt        time.Time `json:"ends_at" binding:"required"`
	IsActive      *bool     `json:"is_active"`
}

// CouponResponse is returned by admin coupon endpoints.
type CouponResponse struct {
	ID            uuid.UUID `json:"id"`
	Code          string    `json:"code"`
	DiscountType  string    `json:"discount_type"`
	DiscountValue int64     `json:"discount_value"`
	MinSubtotal   int64     `json:"min_subtotal"`
	MaxDiscount   *int64    `json:"max_discount"`
	UsageLimit    *int      `json:"usage_limit"`
	PerUserLimit  int       `json:"per_user_limit"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func ToCouponResponse(coupon entity.Coupon) CouponResponse {
	return CouponResponse{
		ID:            coupon.ID,
		Code:          coupon.Code,
		DiscountType:  coupon.DiscountType,
		DiscountValue: coupon.DiscountValue,
		MinSubtotal:   coupon.MinSubtotal,
		MaxDiscount:   coupon.MaxDiscount,
		UsageLimit:    coupon.UsageLimit,
		PerUserLimit:  coupon.PerUserLimit,
		StartsAt:      coupon.StartsAt,
		EndsAt:        coupon.EndsAt,
		IsActive:      coupon.IsActive,
		CreatedAt:     coupon.CreatedAt,
		UpdatedAt:     coupon.UpdatedAt,
	}
}
