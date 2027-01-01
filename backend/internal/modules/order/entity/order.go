package entity

import (
	"time"

	"github.com/google/uuid"
)

// Status is the lifecycle state of a footwear order.
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusPaid       Status = "PAID"
	StatusProcessing Status = "PROCESSING"
	StatusShipped    Status = "SHIPPED"
	StatusDelivered  Status = "DELIVERED"
	StatusExpired    Status = "EXPIRED"
	StatusFailed     Status = "FAILED"
	StatusCancelled  Status = "CANCELLED"
)

// KnownStatuses returns every order status currently persisted.
func KnownStatuses() []Status {
	return []Status{
		StatusPending,
		StatusPaid,
		StatusProcessing,
		StatusShipped,
		StatusDelivered,
		StatusExpired,
		StatusFailed,
		StatusCancelled,
	}
}

// NextFulfillmentStatus returns the only legal admin fulfillment step from current.
func NextFulfillmentStatus(current Status) (Status, bool) {
	switch current {
	case StatusPaid:
		return StatusProcessing, true
	case StatusProcessing:
		return StatusShipped, true
	case StatusShipped:
		return StatusDelivered, true
	default:
		return "", false
	}
}

// ParseStatus normalizes and validates a stored order status.
func ParseStatus(raw string) (Status, bool) {
	status := Status(raw)
	for _, known := range KnownStatuses() {
		if status == known {
			return status, true
		}
	}
	return "", false
}

// ShippingAddressSnapshot freezes the destination chosen at checkout.
type ShippingAddressSnapshot struct {
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	StreetAddress string `json:"street_address"`
	City          string `json:"city"`
	PostalCode    string `json:"postal_code"`
}

// Order is a member purchase awaiting payment or later fulfillment.
type Order struct {
	ID                      uuid.UUID
	OrderNumber             string
	UserID                  uuid.UUID
	ShippingAddressSnapshot ShippingAddressSnapshot
	ItemsSubtotal           int64
	ShippingFee             int64
	DiscountAmount          int64
	CouponCode              string
	TotalAmount             int64
	Status                  Status
	SnapToken               string
	SnapRedirectURL         string
	PaymentType             string
	PaidAt                  *time.Time
	TrackingNumber          string
	ShippedAt               *time.Time
	DeliveredAt             *time.Time
	CreatedAt               time.Time
	UpdatedAt               time.Time
	Items                   []OrderItem
}

// OrderItem is a frozen line of a purchased shoe size variant.
type OrderItem struct {
	ID                  uuid.UUID
	OrderID             uuid.UUID
	ProductVariantID    uuid.UUID
	ProductID           uuid.UUID
	ProductSlug         string
	PrimaryImage        string
	ProductNameSnapshot string
	SizeSnapshot        string
	UnitPrice           int64
	Quantity            int
	Subtotal            int64
}

// BelongsTo reports whether the order is owned by userID.
func (o Order) BelongsTo(userID uuid.UUID) bool {
	return o.UserID == userID
}

// IsFulfillment reports whether admin fulfillment has already started.
func (o Order) IsFulfillment() bool {
	switch o.Status {
	case StatusProcessing, StatusShipped, StatusDelivered:
		return true
	default:
		return false
	}
}

// IsTerminal reports whether the order should ignore further payment transitions.
// Released-stock statuses stay terminal so a late settlement cannot revive them as PAID.
func (o Order) IsTerminal() bool {
	switch o.Status {
	case StatusPaid, StatusProcessing, StatusShipped, StatusDelivered,
		StatusExpired, StatusFailed, StatusCancelled:
		return true
	default:
		return false
	}
}

// HoldsReservedStock is true while checkout stock is still locked for this order.
// Fulfillment statuses do not hold or restore reserved stock.
func (o Order) HoldsReservedStock() bool {
	return o.Status == StatusPending
}

// LineSubtotal computes unit_price * quantity for a cart line.
func LineSubtotal(unitPrice int64, quantity int) int64 {
	return unitPrice * int64(quantity)
}

// CheckedLineSubtotal rejects negative prices and multiplication overflow.
func CheckedLineSubtotal(unitPrice int64, quantity int) (int64, bool) {
	if unitPrice < 0 || quantity < 1 {
		return 0, false
	}
	if unitPrice > 0 && int64(quantity) > (1<<63-1)/unitPrice {
		return 0, false
	}
	return unitPrice * int64(quantity), true
}

// AddMoney adds two non-negative IDR amounts without overflowing int64.
func AddMoney(left, right int64) (int64, bool) {
	if left < 0 || right < 0 {
		return 0, false
	}
	if left > (1<<63-1)-right {
		return 0, false
	}
	return left + right, true
}

// MinPayableTotal is the smallest Midtrans charge. Snap rejects a zero gross amount.
const MinPayableTotal int64 = 1

// OrderTotal is the Midtrans charge: product subtotal minus discount, plus shipping.
// Shipping is never reduced by a coupon.
func OrderTotal(itemsSubtotal, discountAmount, shippingFee int64) (int64, bool) {
	if itemsSubtotal < 0 || discountAmount < 0 || shippingFee < 0 {
		return 0, false
	}
	if discountAmount > itemsSubtotal {
		return 0, false
	}
	return AddMoney(itemsSubtotal-discountAmount, shippingFee)
}

// CapDiscountForMinPayable keeps at least MinPayableTotal after a coupon.
// Shipping stays unchanged; only the product discount is reduced when needed.
func CapDiscountForMinPayable(itemsSubtotal, discountAmount, shippingFee int64) int64 {
	if discountAmount <= 0 {
		return 0
	}
	gross, ok := AddMoney(itemsSubtotal, shippingFee)
	if !ok || gross <= MinPayableTotal {
		return 0
	}
	maxDiscount := gross - MinPayableTotal
	if maxDiscount > itemsSubtotal {
		maxDiscount = itemsSubtotal
	}
	if discountAmount > maxDiscount {
		return maxDiscount
	}
	return discountAmount
}
