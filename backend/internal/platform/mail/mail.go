package mail

import (
	"context"
	"errors"
)

// ErrSMTPNotAccepted means the message was not accepted, so a later retry is safe.
var ErrSMTPNotAccepted = errors.New("smtp did not accept the message")

// ErrSMTPOutcomeUnknown means SMTP may already have accepted the message.
// Callers must not send that same message again.
var ErrSMTPOutcomeUnknown = errors.New("smtp delivery outcome is unknown")

// PasswordResetMailer sends the password-reset link. Implementations must not log the URL.
type PasswordResetMailer interface {
	SendPasswordReset(ctx context.Context, toEmail, resetURL string) error
}

// OrderStatusItem is one purchased size line included in an order email.
type OrderStatusItem struct {
	ProductName string
	Size        string
	Quantity    int
	Subtotal    int64
}

// OrderStatusMessage is the account email for one committed order status.
type OrderStatusMessage struct {
	To             string
	CustomerName   string
	OrderNumber    string
	Status         string
	TrackingNumber string
	Items          []OrderStatusItem
	ItemsSubtotal  int64
	ShippingFee    int64
	DiscountAmount int64
	TotalAmount    int64
	RecipientName  string
	Phone          string
	StreetAddress  string
	City           string
	PostalCode     string
	OrderURL       string
}

// OrderStatusBeforeData runs after SMTP accepts the DATA command and before the message body is written.
// Returning an error aborts the send before the body can be accepted.
type OrderStatusBeforeData func() error

// OrderStatusMailer sends a transactional order-status email. Implementations must not log the body or URL.
type OrderStatusMailer interface {
	SendOrderStatus(ctx context.Context, msg OrderStatusMessage, beforeData OrderStatusBeforeData) error
}
