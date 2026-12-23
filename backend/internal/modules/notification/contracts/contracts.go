package contracts

import (
	"context"

	"github.com/google/uuid"
)

// OrderStatusChange describes a committed order status transition for the order owner.
type OrderStatusChange struct {
	UserID         uuid.UUID
	OrderNumber    string
	Status         string
	TrackingNumber string
}

// OrderStatusNotifier records an in-app notification for an order status change.
// Callers invoke it only after the order transaction has committed.
type OrderStatusNotifier interface {
	NotifyOrderStatus(ctx context.Context, change OrderStatusChange) error
}

// MemberOrderReader lists a member's recent orders that can produce in-app notifications.
type MemberOrderReader interface {
	ListRecentNotifiable(ctx context.Context, userID uuid.UUID, limit int) ([]OrderStatusChange, error)
}
