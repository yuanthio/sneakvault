package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// NotificationRepository persists member in-app notifications.
type NotificationRepository interface {
	Create(ctx context.Context, notification *entity.Notification) error
	ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]entity.Notification, int64, error)
	CountUnread(ctx context.Context, userID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, notificationID, userID uuid.UUID) (*entity.Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error)
}

type notificationRepository struct {
	store *postgres.Store
}

func NewNotificationRepository(store *postgres.Store) NotificationRepository {
	return &notificationRepository{store: store}
}

const notificationColumns = `id, user_id, type, title, body, COALESCE(order_number, ''), read_at, created_at`

// Create inserts a notification on the pool, outside any ambient order transaction.
// A duplicate (user, order, type) is treated as already recorded.
func (r *notificationRepository) Create(ctx context.Context, notification *entity.Notification) error {
	if notification.ID == uuid.Nil {
		notification.ID = uuid.New()
	}
	const q = `
		INSERT INTO notifications (id, user_id, type, title, body, order_number)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))
		ON CONFLICT (user_id, order_number, type) WHERE order_number IS NOT NULL DO NOTHING
		RETURNING created_at
	`
	err := r.store.Pool().QueryRow(
		ctx, q,
		notification.ID,
		notification.UserID,
		string(notification.Type),
		notification.Title,
		notification.Body,
		notification.OrderNumber,
	).Scan(&notification.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return apperrors.Internal("failed to create notification", err)
	}
	return nil
}

func (r *notificationRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]entity.Notification, int64, error) {
	querier := r.store.QuerierFromContext(ctx)

	var total int64
	if err := querier.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count notifications", err)
	}

	const q = `
		SELECT ` + notificationColumns + `
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := querier.Query(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list notifications", err)
	}
	defer rows.Close()

	items := make([]entity.Notification, 0)
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return nil, 0, apperrors.Internal("failed to scan notification", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, apperrors.Internal("failed while iterating notifications", err)
	}
	return items, total, nil
}

func (r *notificationRepository) CountUnread(ctx context.Context, userID uuid.UUID) (int64, error) {
	const q = `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`
	var count int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, userID).Scan(&count); err != nil {
		return 0, apperrors.Internal("failed to count unread notifications", err)
	}
	return count, nil
}

// MarkRead marks one owned notification as read. Repeating it keeps the original read_at.
func (r *notificationRepository) MarkRead(ctx context.Context, notificationID, userID uuid.UUID) (*entity.Notification, error) {
	const q = `
		UPDATE notifications
		SET read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND user_id = $2
		RETURNING ` + notificationColumns
	row := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, notificationID, userID)
	item, err := scanNotification(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("notification not found")
		}
		return nil, apperrors.Internal("failed to mark notification as read", err)
	}
	return &item, nil
}

func (r *notificationRepository) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	const q = `
		UPDATE notifications
		SET read_at = NOW()
		WHERE user_id = $1 AND read_at IS NULL
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, userID)
	if err != nil {
		return 0, apperrors.Internal("failed to mark notifications as read", err)
	}
	return tag.RowsAffected(), nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNotification(row rowScanner) (entity.Notification, error) {
	var item entity.Notification
	var notificationType string
	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&notificationType,
		&item.Title,
		&item.Body,
		&item.OrderNumber,
		&item.ReadAt,
		&item.CreatedAt,
	); err != nil {
		return entity.Notification{}, err
	}
	item.Type = entity.Type(notificationType)
	return item, nil
}
