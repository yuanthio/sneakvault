package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/mail"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

const orderEmailClaimStaleAfter = 30 * time.Second

const orderEmailSendSlots = 4

// OrderAccountReader loads the account that should receive an order email.
type OrderAccountReader interface {
	FindByID(ctx context.Context, id uuid.UUID) (*memberentity.User, error)
}

// OrderStatusEmailService sends one account email per committed order status.
type OrderStatusEmailService struct {
	orders      repository.OrderRepository
	accounts    OrderAccountReader
	deliveries  repository.OrderEmailRepository
	mailer      mail.OrderStatusMailer
	frontendURL string
	log         zerolog.Logger
	slots       chan struct{}
}

var _ contracts.OrderStatusEmailer = (*OrderStatusEmailService)(nil)

func NewOrderStatusEmailService(
	orders repository.OrderRepository,
	accounts OrderAccountReader,
	deliveries repository.OrderEmailRepository,
	mailer mail.OrderStatusMailer,
	frontendURL string,
	log zerolog.Logger,
) *OrderStatusEmailService {
	return &OrderStatusEmailService{
		orders:      orders,
		accounts:    accounts,
		deliveries:  deliveries,
		mailer:      mailer,
		frontendURL: strings.TrimRight(strings.TrimSpace(frontendURL), "/"),
		log:         log,
		slots:       make(chan struct{}, orderEmailSendSlots),
	}
}

// RecordOrderEmailIntent stores the delivery row in the current transaction or on the pool.
// It does not send mail. A missing intent is what previously let a committed status lose its email.
func (s *OrderStatusEmailService) RecordOrderEmailIntent(ctx context.Context, orderID, userID uuid.UUID, status string) error {
	if s == nil || s.deliveries == nil {
		return nil
	}
	parsed, ok := entity.ParseStatus(strings.ToUpper(strings.TrimSpace(status)))
	if !ok || !entity.IsOrderEmailStatus(parsed) {
		return nil
	}
	return s.deliveries.Ensure(ctx, orderID, userID, parsed)
}

// NotifyOrderEmail sends the account email for one committed status.
// Failures are returned to the caller for logging and never change the order.
func (s *OrderStatusEmailService) NotifyOrderEmail(ctx context.Context, change contracts.OrderStatusEmailChange) error {
	if s == nil {
		return nil
	}
	status, ok := entity.ParseStatus(strings.ToUpper(strings.TrimSpace(change.Status)))
	if !ok || !entity.IsOrderEmailStatus(status) {
		return nil
	}
	orderNumber := strings.TrimSpace(change.OrderNumber)
	if orderNumber == "" {
		return fmt.Errorf("order number is required")
	}
	return s.deliver(ctx, orderNumber, status)
}

// DescribeOrderEmail reports the send state for the confirmation a member order page should show.
// It does not create a delivery row for a historical order.
func (s *OrderStatusEmailService) DescribeOrderEmail(ctx context.Context, orderID uuid.UUID, orderStatus string) (contracts.OrderEmailConfirmation, error) {
	none := contracts.OrderEmailConfirmation{State: entity.EmailConfirmationNone}
	if s == nil || s.deliveries == nil || orderID == uuid.Nil {
		return none, nil
	}
	parsed, ok := entity.ParseStatus(strings.ToUpper(strings.TrimSpace(orderStatus)))
	if !ok {
		return none, nil
	}
	emailStatus, ok := entity.EmailConfirmationStatus(parsed)
	if !ok {
		return none, nil
	}
	rows, err := s.deliveries.ListByOrderID(ctx, orderID)
	if err != nil {
		return none, err
	}
	for _, row := range rows {
		if row.Status != emailStatus {
			continue
		}
		return contracts.OrderEmailConfirmation{
			State: entity.EmailConfirmationState(true, row.SentAt != nil, row.SendStartedAt != nil),
		}, nil
	}
	return none, nil
}

// RetryUnsentOrderEmails retries delivery rows that never started SMTP.
// It does not create emails for statuses that were never recorded, and it does not resend an unknown outcome.
func (s *OrderStatusEmailService) RetryUnsentOrderEmails(ctx context.Context, orderNumber string) error {
	if s == nil || s.orders == nil || s.deliveries == nil {
		return nil
	}
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return nil
	}
	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return err
	}
	statuses, err := s.deliveries.ListUnsentStatuses(ctx, order.ID)
	if err != nil {
		return err
	}
	var firstErr error
	for _, status := range statuses {
		if err := s.deliver(ctx, orderNumber, status); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s *OrderStatusEmailService) deliver(ctx context.Context, orderNumber string, status entity.Status) error {
	if s.orders == nil || s.accounts == nil || s.deliveries == nil || s.mailer == nil {
		return fmt.Errorf("order email is not configured")
	}

	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return err
	}
	if order.UserID == uuid.Nil || !entity.OrderReachedEmailStatus(order.Status, status) {
		return nil
	}
	// Record intent before waiting for an SMTP slot so a timeout still leaves a retryable row.
	if err := s.deliveries.Ensure(ctx, order.ID, order.UserID, status); err != nil {
		return err
	}

	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return ctx.Err()
	}

	account, err := s.accounts.FindByID(ctx, order.UserID)
	if err != nil {
		return err
	}
	if account == nil || strings.TrimSpace(account.Email) == "" {
		return fmt.Errorf("order account email is missing")
	}

	claim, err := s.deliveries.Claim(ctx, order.ID, status, orderEmailClaimStaleAfter)
	if err != nil {
		return err
	}
	if claim == nil {
		return nil
	}

	msg := orderStatusMessage(order, account, status, s.orderURL(order.OrderNumber))
	if err := s.mailer.SendOrderStatus(ctx, msg, func() error {
		// Mark started only when SMTP is ready for the body. A crash before this point can retry safely.
		return s.deliveries.MarkSendStarted(ctx, claim.ID)
	}); err != nil {
		// Only a definite non-acceptance may clear send_started_at. Any other error can mean the mail already left.
		if errors.Is(err, mail.ErrSMTPNotAccepted) {
			if releaseErr := s.deliveries.Release(ctx, claim.ID); releaseErr != nil {
				s.log.Error().
					Err(releaseErr).
					Str("order_number", order.OrderNumber).
					Str("status", string(status)).
					Msg("failed to release order email claim")
			}
			return err
		}
		if markErr := s.deliveries.MarkSendStarted(ctx, claim.ID); markErr != nil {
			if appErr, ok := apperrors.AsAppError(markErr); !ok || appErr.Kind != apperrors.KindConflict {
				s.log.Error().
					Err(markErr).
					Str("order_number", order.OrderNumber).
					Str("status", string(status)).
					Msg("failed to mark uncertain order email send")
			}
		}
		s.log.Error().
			Str("order_number", order.OrderNumber).
			Str("status", string(status)).
			Msg("order status email outcome unknown; not retrying")
		return err
	}
	if err := s.deliveries.MarkSent(ctx, claim.ID); err != nil {
		// The message already left SMTP. Retry the sent mark so a later claim cannot mail it again.
		if retryErr := s.deliveries.MarkSent(ctx, claim.ID); retryErr != nil {
			return retryErr
		}
	}
	s.log.Info().
		Str("order_number", order.OrderNumber).
		Str("status", string(status)).
		Str("user_id", order.UserID.String()).
		Msg("order status email sent")
	return nil
}

func (s *OrderStatusEmailService) orderURL(orderNumber string) string {
	if s.frontendURL == "" || orderNumber == "" {
		return ""
	}
	parsed, err := url.Parse(s.frontendURL)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/account/orders/" + url.PathEscape(orderNumber)
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String()
}

func orderStatusMessage(order *entity.Order, account *memberentity.User, status entity.Status, orderURL string) mail.OrderStatusMessage {
	items := make([]mail.OrderStatusItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, mail.OrderStatusItem{
			ProductName: item.ProductNameSnapshot,
			Size:        item.SizeSnapshot,
			Quantity:    item.Quantity,
			Subtotal:    item.Subtotal,
		})
	}
	tracking := ""
	if status == entity.StatusShipped {
		tracking = order.TrackingNumber
	}
	return mail.OrderStatusMessage{
		To:             account.Email,
		CustomerName:   account.Name,
		OrderNumber:    order.OrderNumber,
		Status:         string(status),
		TrackingNumber: tracking,
		Items:          items,
		ItemsSubtotal:  order.ItemsSubtotal,
		ShippingFee:    order.ShippingFee,
		DiscountAmount: order.DiscountAmount,
		TotalAmount:    order.TotalAmount,
		RecipientName:  order.ShippingAddressSnapshot.RecipientName,
		Phone:          order.ShippingAddressSnapshot.Phone,
		StreetAddress:  order.ShippingAddressSnapshot.StreetAddress,
		City:           order.ShippingAddressSnapshot.City,
		PostalCode:     order.ShippingAddressSnapshot.PostalCode,
		OrderURL:       orderURL,
	}
}
