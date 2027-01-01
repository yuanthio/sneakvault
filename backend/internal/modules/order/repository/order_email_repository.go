package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// OrderEmailClaim is one exclusive send attempt for an order status email.
type OrderEmailClaim struct {
	ID     uuid.UUID
	Status entity.Status
}

// OrderEmailDelivery is the stored send progress for one order status.
type OrderEmailDelivery struct {
	Status        entity.Status
	SendStartedAt *time.Time
	SentAt        *time.Time
}

// OrderEmailRepository records order-status email delivery.
// Intent rows join the ambient order transaction. Claim and send marks use the pool after commit.
type OrderEmailRepository interface {
	Ensure(ctx context.Context, orderID, userID uuid.UUID, status entity.Status) error
	Claim(ctx context.Context, orderID uuid.UUID, status entity.Status, staleAfter time.Duration) (*OrderEmailClaim, error)
	MarkSendStarted(ctx context.Context, claimID uuid.UUID) error
	MarkSent(ctx context.Context, claimID uuid.UUID) error
	Release(ctx context.Context, claimID uuid.UUID) error
	ListUnsentStatuses(ctx context.Context, orderID uuid.UUID) ([]entity.Status, error)
	ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]OrderEmailDelivery, error)
}

type orderEmailRepository struct {
	store *postgres.Store
}

func NewOrderEmailRepository(store *postgres.Store) OrderEmailRepository {
	return &orderEmailRepository{store: store}
}

// Ensure inserts the delivery intent. Inside an order transaction it commits with the status change.
func (r *orderEmailRepository) Ensure(ctx context.Context, orderID, userID uuid.UUID, status entity.Status) error {
	if orderID == uuid.Nil || userID == uuid.Nil || !entity.IsOrderEmailStatus(status) {
		return apperrors.Validation("order email delivery is invalid")
	}
	_, err := r.store.QuerierFromContext(ctx).Exec(ctx, `
		INSERT INTO order_status_emails (order_id, user_id, status)
		VALUES ($1, $2, $3)
		ON CONFLICT (order_id, status) DO NOTHING
	`, orderID, userID, string(status))
	if err != nil {
		return apperrors.Internal("failed to record order email delivery", err)
	}
	return nil
}

// Claim takes a retryable row. A send that already started is never claimed again.
func (r *orderEmailRepository) Claim(ctx context.Context, orderID uuid.UUID, status entity.Status, staleAfter time.Duration) (*OrderEmailClaim, error) {
	if orderID == uuid.Nil || !entity.IsOrderEmailStatus(status) {
		return nil, apperrors.Validation("order email delivery is invalid")
	}
	if staleAfter <= 0 {
		staleAfter = 30 * time.Second
	}
	staleBefore := time.Now().UTC().Add(-staleAfter)

	var claim OrderEmailClaim
	var rawStatus string
	err := r.store.Pool().QueryRow(ctx, `
		UPDATE order_status_emails
		SET claimed_at = NOW()
		WHERE order_id = $1
		  AND status = $2
		  AND sent_at IS NULL
		  AND send_started_at IS NULL
		  AND (claimed_at IS NULL OR claimed_at < $3)
		RETURNING id, status
	`, orderID, string(status), staleBefore).Scan(&claim.ID, &rawStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, apperrors.Internal("failed to claim order email delivery", err)
	}
	claim.Status = entity.Status(rawStatus)
	return &claim, nil
}

// MarkSendStarted records that the SMTP DATA body is about to be written or may already have been accepted.
func (r *orderEmailRepository) MarkSendStarted(ctx context.Context, claimID uuid.UUID) error {
	if claimID == uuid.Nil {
		return apperrors.Validation("order email claim is required")
	}
	tag, err := r.store.Pool().Exec(ctx, `
		UPDATE order_status_emails
		SET send_started_at = NOW()
		WHERE id = $1
		  AND sent_at IS NULL
		  AND send_started_at IS NULL
	`, claimID)
	if err != nil {
		return apperrors.Internal("failed to mark order email send started", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.Conflict("order email send already started")
	}
	return nil
}

func (r *orderEmailRepository) MarkSent(ctx context.Context, claimID uuid.UUID) error {
	if claimID == uuid.Nil {
		return apperrors.Validation("order email claim is required")
	}
	tag, err := r.store.Pool().Exec(ctx, `
		UPDATE order_status_emails
		SET sent_at = NOW(), claimed_at = NULL
		WHERE id = $1 AND sent_at IS NULL
	`, claimID)
	if err != nil {
		return apperrors.Internal("failed to mark order email sent", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	return nil
}

// Release reopens a claim after SMTP has definitely not accepted the message.
func (r *orderEmailRepository) Release(ctx context.Context, claimID uuid.UUID) error {
	if claimID == uuid.Nil {
		return apperrors.Validation("order email claim is required")
	}
	_, err := r.store.Pool().Exec(ctx, `
		UPDATE order_status_emails
		SET claimed_at = NULL, send_started_at = NULL
		WHERE id = $1
		  AND sent_at IS NULL
	`, claimID)
	if err != nil {
		return apperrors.Internal("failed to release order email claim", err)
	}
	return nil
}

func (r *orderEmailRepository) ListUnsentStatuses(ctx context.Context, orderID uuid.UUID) ([]entity.Status, error) {
	if orderID == uuid.Nil {
		return nil, apperrors.Validation("order id is required")
	}
	rows, err := r.store.Pool().Query(ctx, `
		SELECT status
		FROM order_status_emails
		WHERE order_id = $1
		  AND sent_at IS NULL
		  AND send_started_at IS NULL
		ORDER BY created_at ASC, status ASC
	`, orderID)
	if err != nil {
		return nil, apperrors.Internal("failed to list unsent order emails", err)
	}
	defer rows.Close()

	statuses := make([]entity.Status, 0)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, apperrors.Internal("failed to scan unsent order email", err)
		}
		status, ok := entity.ParseStatus(raw)
		if !ok || !entity.IsOrderEmailStatus(status) {
			continue
		}
		statuses = append(statuses, status)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate unsent order emails", err)
	}
	return statuses, nil
}

func (r *orderEmailRepository) ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]OrderEmailDelivery, error) {
	if orderID == uuid.Nil {
		return nil, apperrors.Validation("order id is required")
	}
	rows, err := r.store.Pool().Query(ctx, `
		SELECT status, send_started_at, sent_at
		FROM order_status_emails
		WHERE order_id = $1
		ORDER BY created_at ASC, status ASC
	`, orderID)
	if err != nil {
		return nil, apperrors.Internal("failed to list order email deliveries", err)
	}
	defer rows.Close()

	deliveries := make([]OrderEmailDelivery, 0)
	for rows.Next() {
		var raw string
		var delivery OrderEmailDelivery
		if err := rows.Scan(&raw, &delivery.SendStartedAt, &delivery.SentAt); err != nil {
			return nil, apperrors.Internal("failed to scan order email delivery", err)
		}
		status, ok := entity.ParseStatus(raw)
		if !ok || !entity.IsOrderEmailStatus(status) {
			continue
		}
		delivery.Status = status
		deliveries = append(deliveries, delivery)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate order email deliveries", err)
	}
	return deliveries, nil
}
