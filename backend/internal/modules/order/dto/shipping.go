package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
)

// UpsertShippingRateRequest is the admin payload for creating or updating a rate.
type UpsertShippingRateRequest struct {
	City      string `json:"city" binding:"required"`
	Fee       *int64 `json:"fee" binding:"required"`
	IsDefault *bool  `json:"is_default"`
}

// ShippingRateResponse is returned by admin shipping-rate endpoints.
type ShippingRateResponse struct {
	ID        uuid.UUID `json:"id"`
	City      string    `json:"city"`
	Fee       int64     `json:"fee"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToShippingRateResponse(rate entity.ShippingRate) ShippingRateResponse {
	return ShippingRateResponse{
		ID:        rate.ID,
		City:      rate.City,
		Fee:       rate.Fee,
		IsDefault: rate.IsDefault,
		CreatedAt: rate.CreatedAt,
		UpdatedAt: rate.UpdatedAt,
	}
}

// CheckoutQuoteResponse is the priced cart without creating an order.
type CheckoutQuoteResponse struct {
	ItemsSubtotal  int64                  `json:"items_subtotal"`
	ShippingFee    int64                  `json:"shipping_fee"`
	DiscountAmount int64                  `json:"discount_amount"`
	CouponCode     string                 `json:"coupon_code,omitempty"`
	TotalAmount    int64                  `json:"total_amount"`
	City           string                 `json:"city"`
	Items          []CheckoutItemResponse `json:"items"`
}
