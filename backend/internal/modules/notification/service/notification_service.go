package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/repository"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

const recoverOrderLimit = 20

// NotificationService manages member in-app order status notifications.
type NotificationService struct {
	repo   repository.NotificationRepository
	orders contracts.MemberOrderReader
	log    zerolog.Logger
}

var _ contracts.OrderStatusNotifier = (*NotificationService)(nil)

func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo, log: zerolog.Nop()}
}

// SetRecovery attaches the order reader used to recreate notifications missed after a status commit.
func (s *NotificationService) SetRecovery(orders contracts.MemberOrderReader, log zerolog.Logger) {
	s.orders = orders
	s.log = log
}

// NotifyOrderStatus records one in-app notification for a committed order status change.
func (s *NotificationService) NotifyOrderStatus(ctx context.Context, change contracts.OrderStatusChange) error {
	notification, ok := entity.ForOrderStatus(change.UserID, change.OrderNumber, change.Status, change.TrackingNumber)
	if !ok {
		return apperrors.Validation("order status is not notifiable")
	}
	return s.repo.Create(ctx, &notification)
}

// List returns the authenticated member's notifications newest-first.
func (s *NotificationService) List(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]dto.NotificationResponse, response.Meta, error) {
	s.recoverMissing(ctx, userID)
	pagination := response.NormalizePagination(page, pageSize)
	items, total, err := s.repo.ListByUserID(ctx, userID, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}
	out := make([]dto.NotificationResponse, 0, len(items))
	for _, item := range items {
		out = append(out, dto.ToNotificationResponse(item))
	}
	return out, response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

// UnreadCount returns how many of the member's notifications are unread.
func (s *NotificationService) UnreadCount(ctx context.Context, userID uuid.UUID) (*dto.UnreadCountResponse, error) {
	s.recoverMissing(ctx, userID)
	count, err := s.repo.CountUnread(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &dto.UnreadCountResponse{UnreadCount: count}, nil
}

// recoverMissing recreates notifications for recent committed order statuses.
// A recovery failure is logged and never fails the member's notification read.
func (s *NotificationService) recoverMissing(ctx context.Context, userID uuid.UUID) {
	if s.orders == nil {
		return
	}
	orders, err := s.orders.ListRecentNotifiable(ctx, userID, recoverOrderLimit)
	if err != nil {
		s.log.Error().Err(err).Str("user_id", userID.String()).Msg("failed to load orders for notification recovery")
		return
	}
	for _, change := range orders {
		if err := s.NotifyOrderStatus(ctx, change); err != nil {
			s.log.Error().
				Err(err).
				Str("order_number", change.OrderNumber).
				Str("status", change.Status).
				Msg("failed to recover order status notification")
		}
	}
}

// MarkRead marks one notification owned by the member as read.
func (s *NotificationService) MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*dto.NotificationResponse, error) {
	if notificationID == uuid.Nil {
		return nil, apperrors.Validation("invalid notification id")
	}
	item, err := s.repo.MarkRead(ctx, notificationID, userID)
	if err != nil {
		return nil, err
	}
	if !item.BelongsTo(userID) {
		return nil, apperrors.NotFound("notification not found")
	}
	result := dto.ToNotificationResponse(*item)
	return &result, nil
}

// MarkAllRead marks every unread notification owned by the member as read.
func (s *NotificationService) MarkAllRead(ctx context.Context, userID uuid.UUID) (*dto.MarkAllReadResponse, error) {
	updated, err := s.repo.MarkAllRead(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &dto.MarkAllReadResponse{Updated: updated}, nil
}
