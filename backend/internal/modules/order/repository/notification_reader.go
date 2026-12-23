package repository

import (
	"context"

	"github.com/google/uuid"

	notificationcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
)

// MemberOrderReader adapts order persistence to the notification recovery contract.
type MemberOrderReader struct {
	orders OrderRepository
}

func NewMemberOrderReader(orders OrderRepository) *MemberOrderReader {
	return &MemberOrderReader{orders: orders}
}

func (r *MemberOrderReader) ListRecentNotifiable(ctx context.Context, userID uuid.UUID, limit int) ([]notificationcontracts.OrderStatusChange, error) {
	orders, err := r.orders.ListRecentNotifiable(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	changes := make([]notificationcontracts.OrderStatusChange, 0, len(orders))
	for _, order := range orders {
		changes = append(changes, notificationcontracts.OrderStatusChange{
			UserID:         order.UserID,
			OrderNumber:    order.OrderNumber,
			Status:         string(order.Status),
			TrackingNumber: order.TrackingNumber,
		})
	}
	return changes, nil
}
