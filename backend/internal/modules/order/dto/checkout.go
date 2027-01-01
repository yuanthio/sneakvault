package dto

import "github.com/google/uuid"

// CheckoutRequest is the member cart payload for POST /checkout.
// Client-sent prices are intentionally absent — totals come from the database.
type CheckoutRequest struct {
	AddressID  uuid.UUID             `json:"address_id" binding:"required"`
	Items      []CheckoutItemRequest `json:"items" binding:"required,min=1,dive"`
	CouponCode string                `json:"coupon_code"`
}

// CheckoutItemRequest identifies a shoe size variant and desired quantity.
type CheckoutItemRequest struct {
	ProductVariantID uuid.UUID `json:"product_variant_id" binding:"required"`
	Quantity         int       `json:"quantity" binding:"required,min=1"`
}

// CheckoutResponse is returned after stock reservation and Snap token creation.
type CheckoutResponse struct {
	OrderNumber     string                 `json:"order_number"`
	Status          string                 `json:"status"`
	ItemsSubtotal   int64                  `json:"items_subtotal"`
	ShippingFee     int64                  `json:"shipping_fee"`
	DiscountAmount  int64                  `json:"discount_amount"`
	CouponCode      string                 `json:"coupon_code,omitempty"`
	TotalAmount     int64                  `json:"total_amount"`
	SnapToken       string                 `json:"snap_token"`
	SnapRedirectURL string                 `json:"snap_redirect_url"`
	Items           []CheckoutItemResponse `json:"items"`
}

// CheckoutItemResponse mirrors persisted order_items for the client.
type CheckoutItemResponse struct {
	ID                  uuid.UUID `json:"id"`
	ProductVariantID    uuid.UUID `json:"product_variant_id"`
	ProductID           uuid.UUID `json:"product_id"`
	ProductSlug         string    `json:"product_slug"`
	ProductNameSnapshot string    `json:"product_name"`
	SizeSnapshot        string    `json:"size"`
	UnitPrice           int64     `json:"unit_price"`
	Quantity            int       `json:"quantity"`
	Subtotal            int64     `json:"subtotal"`
}
