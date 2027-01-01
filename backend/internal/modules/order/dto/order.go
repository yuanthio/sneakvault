package dto

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
)

// AdminOrderListQuery filters the admin order list.
type AdminOrderListQuery struct {
	Status      string
	OrderNumber string
}

// AdminDashboard is returned by GET /admin/dashboard.
type AdminDashboard struct {
	ProductCount   int64             `json:"product_count"`
	OrdersByStatus map[string]int64  `json:"orders_by_status"`
	LowStock       []LowStockVariant `json:"low_stock"`
}

// LowStockVariant is a size row at or below the dashboard stock threshold.
type LowStockVariant struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	ProductSlug string `json:"product_slug"`
	VariantID   string `json:"variant_id"`
	Size        string `json:"size"`
	SKU         string `json:"sku"`
	Stock       int    `json:"stock"`
}

// FulfillmentRequest is the admin payload for PUT /admin/orders/:order_number/fulfillment.
type FulfillmentRequest struct {
	Status         string `json:"status" binding:"required"`
	TrackingNumber string `json:"tracking_number"`
}

// OrderSummary is returned by GET /orders (list).
type OrderSummary struct {
	OrderNumber    string     `json:"order_number"`
	Status         string     `json:"status"`
	TotalAmount    int64      `json:"total_amount"`
	PaymentType    string     `json:"payment_type,omitempty"`
	ItemCount      int        `json:"item_count"`
	PreviewImages  []string   `json:"preview_images"`
	CreatedAt      time.Time  `json:"created_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	ShippedAt      *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	TrackingNumber string     `json:"tracking_number,omitempty"`
	CanContinuePay bool       `json:"can_continue_pay"`
	CanCancel      bool       `json:"can_cancel"`
}

// EmailConfirmation is the member-facing send state for an order status email.
type EmailConfirmation struct {
	State string `json:"state"`
}

// OrderDetail is returned by GET /orders/:order_number.
type OrderDetail struct {
	OrderNumber             string                         `json:"order_number"`
	Status                  string                         `json:"status"`
	ItemsSubtotal           int64                          `json:"items_subtotal"`
	ShippingFee             int64                          `json:"shipping_fee"`
	DiscountAmount          int64                          `json:"discount_amount"`
	CouponCode              string                         `json:"coupon_code,omitempty"`
	TotalAmount             int64                          `json:"total_amount"`
	PaymentType             string                         `json:"payment_type,omitempty"`
	SnapToken               string                         `json:"snap_token,omitempty"`
	SnapRedirectURL         string                         `json:"snap_redirect_url,omitempty"`
	ShippingAddressSnapshot entity.ShippingAddressSnapshot `json:"shipping_address"`
	Items                   []CheckoutItemResponse         `json:"items"`
	CreatedAt               time.Time                      `json:"created_at"`
	UpdatedAt               time.Time                      `json:"updated_at"`
	PaidAt                  *time.Time                     `json:"paid_at,omitempty"`
	ShippedAt               *time.Time                     `json:"shipped_at,omitempty"`
	DeliveredAt             *time.Time                     `json:"delivered_at,omitempty"`
	TrackingNumber          string                         `json:"tracking_number,omitempty"`
	CanContinuePay          bool                           `json:"can_continue_pay"`
	CanCancel               bool                           `json:"can_cancel"`
	EmailConfirmation       *EmailConfirmation             `json:"email_confirmation,omitempty"`
}

func ToOrderSummary(order entity.Order) OrderSummary {
	return OrderSummary{
		OrderNumber:    order.OrderNumber,
		Status:         string(order.Status),
		TotalAmount:    order.TotalAmount,
		PaymentType:    order.PaymentType,
		ItemCount:      len(order.Items),
		PreviewImages:  previewImages(order.Items),
		CreatedAt:      order.CreatedAt,
		PaidAt:         order.PaidAt,
		ShippedAt:      order.ShippedAt,
		DeliveredAt:    order.DeliveredAt,
		TrackingNumber: order.TrackingNumber,
		CanContinuePay: order.Status == entity.StatusPending && order.SnapToken != "",
		CanCancel:      order.Status == entity.StatusPending,
	}
}

const maxOrderPreviewImages = 3

func previewImages(items []entity.OrderItem) []string {
	out := make([]string, 0, maxOrderPreviewImages)
	seen := make(map[uuid.UUID]struct{}, len(items))
	for _, item := range items {
		imageURL := strings.TrimSpace(item.PrimaryImage)
		if imageURL == "" || item.ProductID == uuid.Nil {
			continue
		}
		if _, exists := seen[item.ProductID]; exists {
			continue
		}
		seen[item.ProductID] = struct{}{}
		out = append(out, imageURL)
		if len(out) == maxOrderPreviewImages {
			break
		}
	}
	return out
}

func ToOrderDetail(order entity.Order) OrderDetail {
	items := make([]CheckoutItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, CheckoutItemResponse{
			ID:                  item.ID,
			ProductVariantID:    item.ProductVariantID,
			ProductID:           item.ProductID,
			ProductSlug:         item.ProductSlug,
			ProductNameSnapshot: item.ProductNameSnapshot,
			SizeSnapshot:        item.SizeSnapshot,
			UnitPrice:           item.UnitPrice,
			Quantity:            item.Quantity,
			Subtotal:            item.Subtotal,
		})
	}

	itemsSubtotal, shippingFee := orderMoneyBreakdown(order)
	detail := OrderDetail{
		OrderNumber:             order.OrderNumber,
		Status:                  string(order.Status),
		ItemsSubtotal:           itemsSubtotal,
		ShippingFee:             shippingFee,
		DiscountAmount:          order.DiscountAmount,
		CouponCode:              order.CouponCode,
		TotalAmount:             order.TotalAmount,
		PaymentType:             order.PaymentType,
		ShippingAddressSnapshot: order.ShippingAddressSnapshot,
		Items:                   items,
		CreatedAt:               order.CreatedAt,
		UpdatedAt:               order.UpdatedAt,
		PaidAt:                  order.PaidAt,
		ShippedAt:               order.ShippedAt,
		DeliveredAt:             order.DeliveredAt,
		TrackingNumber:          order.TrackingNumber,
		CanContinuePay:          order.Status == entity.StatusPending && order.SnapToken != "",
		CanCancel:               order.Status == entity.StatusPending,
	}
	// Only expose Snap credentials while the order is still payable.
	if order.Status == entity.StatusPending {
		detail.SnapToken = order.SnapToken
		detail.SnapRedirectURL = order.SnapRedirectURL
	}
	return detail
}

func orderMoneyBreakdown(order entity.Order) (int64, int64) {
	if order.ItemsSubtotal == 0 && order.ShippingFee == 0 && order.TotalAmount > 0 {
		return order.TotalAmount, 0
	}
	return order.ItemsSubtotal, order.ShippingFee
}

// ToAdminOrderDetail returns store order detail without Snap payment credentials.
func ToAdminOrderDetail(order entity.Order) OrderDetail {
	detail := ToOrderDetail(order)
	detail.SnapToken = ""
	detail.SnapRedirectURL = ""
	detail.CanContinuePay = false
	return detail
}
