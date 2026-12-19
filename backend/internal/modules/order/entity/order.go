package entity

import (
	"time"

	"github.com/google/uuid"
)

// Status is the lifecycle state of a footwear order.
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusPaid      Status = "PAID"
	StatusExpired   Status = "EXPIRED"
	StatusFailed    Status = "FAILED"
	StatusCancelled Status = "CANCELLED"
)

// KnownStatuses returns the payment lifecycle statuses currently persisted.
func KnownStatuses() []Status {
	return []Status{StatusPending, StatusPaid, StatusExpired, StatusFailed, StatusCancelled}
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

// Order is a member purchase awaiting or completing Midtrans payment.
type Order struct {
	ID                      uuid.UUID
	OrderNumber             string
	UserID                  uuid.UUID
	ShippingAddressSnapshot ShippingAddressSnapshot
	TotalAmount             int64
	Status                  Status
	SnapToken               string
	SnapRedirectURL         string
	PaymentType             string
	PaidAt                  *time.Time
	CreatedAt               time.Time
	UpdatedAt               time.Time
	Items                   []OrderItem
}

// OrderItem is a frozen line of a purchased shoe size variant.
type OrderItem struct {
	ID                  uuid.UUID
	OrderID             uuid.UUID
	ProductVariantID    uuid.UUID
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

// IsTerminal reports whether the order should ignore further payment transitions.
func (o Order) IsTerminal() bool {
	switch o.Status {
	case StatusPaid, StatusExpired, StatusFailed, StatusCancelled:
		return true
	default:
		return false
	}
}

// HoldsReservedStock is true while checkout stock is still locked for this order.
func (o Order) HoldsReservedStock() bool {
	return o.Status == StatusPending
}

// LineSubtotal computes unit_price * quantity for a cart line.
func LineSubtotal(unitPrice int64, quantity int) int64 {
	return unitPrice * int64(quantity)
}
