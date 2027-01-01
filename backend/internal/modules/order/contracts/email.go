package contracts

import (
	"context"

	"github.com/google/uuid"
)

// OrderStatusEmailChange describes a committed status that may email the account owner.
type OrderStatusEmailChange struct {
	OrderNumber    string
	Status         string
	TrackingNumber string
}

// OrderEmailConfirmation is the member-facing send state for one order status email.
type OrderEmailConfirmation struct {
	State string
}

// OrderStatusEmailer records and sends at most one account email for a committed order status.
// RecordOrderEmailIntent joins the order transaction. Notify runs only after commit.
// A send failure must not change order status or stock.
type OrderStatusEmailer interface {
	RecordOrderEmailIntent(ctx context.Context, orderID, userID uuid.UUID, status string) error
	NotifyOrderEmail(ctx context.Context, change OrderStatusEmailChange) error
	RetryUnsentOrderEmails(ctx context.Context, orderNumber string) error
	DescribeOrderEmail(ctx context.Context, orderID uuid.UUID, orderStatus string) (OrderEmailConfirmation, error)
}
