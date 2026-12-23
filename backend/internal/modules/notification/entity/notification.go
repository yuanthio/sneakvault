package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Type classifies an in-app order status notification.
type Type string

const (
	TypeOrderPaid       Type = "ORDER_PAID"
	TypeOrderCancelled  Type = "ORDER_CANCELLED"
	TypeOrderExpired    Type = "ORDER_EXPIRED"
	TypeOrderFailed     Type = "ORDER_FAILED"
	TypeOrderProcessing Type = "ORDER_PROCESSING"
	TypeOrderShipped    Type = "ORDER_SHIPPED"
	TypeOrderDelivered  Type = "ORDER_DELIVERED"
)

// Notification is a member-facing in-app message about an order status change.
type Notification struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Type        Type
	Title       string
	Body        string
	OrderNumber string
	ReadAt      *time.Time
	CreatedAt   time.Time
}

// BelongsTo reports whether the notification is owned by userID.
func (n Notification) BelongsTo(userID uuid.UUID) bool {
	return n.UserID == userID
}

// IsRead reports whether the member has already read the notification.
func (n Notification) IsRead() bool {
	return n.ReadAt != nil
}

// ForOrderStatus builds the member notification for a committed order status.
// PENDING is not a notifiable transition.
func ForOrderStatus(userID uuid.UUID, orderNumber, status, trackingNumber string) (Notification, bool) {
	orderNumber = strings.TrimSpace(orderNumber)
	trackingNumber = strings.TrimSpace(trackingNumber)
	if userID == uuid.Nil || orderNumber == "" {
		return Notification{}, false
	}

	notification := Notification{
		UserID:      userID,
		OrderNumber: orderNumber,
	}
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PAID":
		notification.Type = TypeOrderPaid
		notification.Title = "Payment received"
		notification.Body = fmt.Sprintf("Payment for order %s was received.", orderNumber)
	case "CANCELLED":
		notification.Type = TypeOrderCancelled
		notification.Title = "Order cancelled"
		notification.Body = fmt.Sprintf("Order %s was cancelled.", orderNumber)
	case "EXPIRED":
		notification.Type = TypeOrderExpired
		notification.Title = "Order expired"
		notification.Body = fmt.Sprintf("Order %s expired because payment was not completed.", orderNumber)
	case "FAILED":
		notification.Type = TypeOrderFailed
		notification.Title = "Payment failed"
		notification.Body = fmt.Sprintf("Payment for order %s failed.", orderNumber)
	case "PROCESSING":
		notification.Type = TypeOrderProcessing
		notification.Title = "Order is being processed"
		notification.Body = fmt.Sprintf("Order %s is being prepared for shipment.", orderNumber)
	case "SHIPPED":
		notification.Type = TypeOrderShipped
		notification.Title = "Order shipped"
		notification.Body = fmt.Sprintf("Order %s has been shipped.", orderNumber)
		if trackingNumber != "" {
			notification.Body = fmt.Sprintf("Order %s has been shipped. Tracking number: %s.", orderNumber, trackingNumber)
		}
	case "DELIVERED":
		notification.Type = TypeOrderDelivered
		notification.Title = "Order delivered"
		notification.Body = fmt.Sprintf("Order %s was delivered.", orderNumber)
	default:
		return Notification{}, false
	}
	return notification, true
}
