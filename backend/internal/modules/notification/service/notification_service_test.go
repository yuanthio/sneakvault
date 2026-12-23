package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryNotificationRepo struct {
	items     map[uuid.UUID]*entity.Notification
	createErr error
	clock     time.Time
}

func newMemoryNotificationRepo() *memoryNotificationRepo {
	return &memoryNotificationRepo{
		items: make(map[uuid.UUID]*entity.Notification),
		clock: time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC),
	}
}

func (r *memoryNotificationRepo) Create(_ context.Context, notification *entity.Notification) error {
	if r.createErr != nil {
		return r.createErr
	}
	for _, existing := range r.items {
		if existing.UserID == notification.UserID &&
			existing.OrderNumber == notification.OrderNumber &&
			existing.Type == notification.Type &&
			notification.OrderNumber != "" {
			return nil
		}
	}
	if notification.ID == uuid.Nil {
		notification.ID = uuid.New()
	}
	r.clock = r.clock.Add(time.Second)
	notification.CreatedAt = r.clock
	clone := *notification
	r.items[notification.ID] = &clone
	return nil
}

func (r *memoryNotificationRepo) ListByUserID(_ context.Context, userID uuid.UUID, limit, offset int) ([]entity.Notification, int64, error) {
	matched := make([]entity.Notification, 0)
	for _, item := range r.items {
		if item.UserID == userID {
			matched = append(matched, *item)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := int64(len(matched))
	if offset >= len(matched) {
		return []entity.Notification{}, total, nil
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[offset:end], total, nil
}

func (r *memoryNotificationRepo) CountUnread(_ context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	for _, item := range r.items {
		if item.UserID == userID && item.ReadAt == nil {
			count++
		}
	}
	return count, nil
}

func (r *memoryNotificationRepo) MarkRead(_ context.Context, notificationID, userID uuid.UUID) (*entity.Notification, error) {
	item, ok := r.items[notificationID]
	if !ok || item.UserID != userID {
		return nil, apperrors.NotFound("notification not found")
	}
	if item.ReadAt == nil {
		r.clock = r.clock.Add(time.Second)
		readAt := r.clock
		item.ReadAt = &readAt
	}
	clone := *item
	return &clone, nil
}

func (r *memoryNotificationRepo) MarkAllRead(_ context.Context, userID uuid.UUID) (int64, error) {
	var updated int64
	for _, item := range r.items {
		if item.UserID == userID && item.ReadAt == nil {
			r.clock = r.clock.Add(time.Second)
			readAt := r.clock
			item.ReadAt = &readAt
			updated++
		}
	}
	return updated, nil
}

func assertKind(t *testing.T, err error, kind apperrors.Kind) {
	t.Helper()
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != kind {
		t.Fatalf("expected %s, got %v", kind, err)
	}
}

func TestNotifyOrderStatusCreatesEachStatusType(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status string
		want   entity.Type
	}{
		{"PAID", entity.TypeOrderPaid},
		{"CANCELLED", entity.TypeOrderCancelled},
		{"EXPIRED", entity.TypeOrderExpired},
		{"FAILED", entity.TypeOrderFailed},
		{"PROCESSING", entity.TypeOrderProcessing},
		{"SHIPPED", entity.TypeOrderShipped},
		{"DELIVERED", entity.TypeOrderDelivered},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			t.Parallel()
			repo := newMemoryNotificationRepo()
			svc := NewNotificationService(repo)
			userID := uuid.New()

			err := svc.NotifyOrderStatus(context.Background(), contracts.OrderStatusChange{
				UserID:         userID,
				OrderNumber:    "SV-NOTIFY-1",
				Status:         tc.status,
				TrackingNumber: "JX123",
			})
			if err != nil {
				t.Fatalf("notify: %v", err)
			}
			if len(repo.items) != 1 {
				t.Fatalf("notifications=%d want 1", len(repo.items))
			}
			for _, item := range repo.items {
				if item.Type != tc.want || item.UserID != userID || item.OrderNumber != "SV-NOTIFY-1" {
					t.Fatalf("unexpected notification: %+v", item)
				}
				if item.Title == "" || item.Body == "" {
					t.Fatalf("notification copy is empty: %+v", item)
				}
				if item.ReadAt != nil {
					t.Fatalf("new notification must be unread")
				}
			}
		})
	}
}

func TestNotifyOrderStatusRejectsPendingAndPropagatesWriteFailure(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	userID := uuid.New()

	err := svc.NotifyOrderStatus(context.Background(), contracts.OrderStatusChange{
		UserID: userID, OrderNumber: "SV-NOTIFY-2", Status: "PENDING",
	})
	assertKind(t, err, apperrors.KindValidation)
	if len(repo.items) != 0 {
		t.Fatalf("pending order must not create a notification")
	}

	repo.createErr = errors.New("insert failed")
	err = svc.NotifyOrderStatus(context.Background(), contracts.OrderStatusChange{
		UserID: userID, OrderNumber: "SV-NOTIFY-2", Status: "PAID",
	})
	if err == nil {
		t.Fatal("expected write failure")
	}
}

func TestNotifyOrderStatusIsIdempotentPerOrderStatus(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	change := contracts.OrderStatusChange{UserID: uuid.New(), OrderNumber: "SV-NOTIFY-3", Status: "PAID"}

	if err := svc.NotifyOrderStatus(context.Background(), change); err != nil {
		t.Fatalf("first notify: %v", err)
	}
	if err := svc.NotifyOrderStatus(context.Background(), change); err != nil {
		t.Fatalf("duplicate notify: %v", err)
	}
	if len(repo.items) != 1 {
		t.Fatalf("notifications=%d want 1", len(repo.items))
	}
}

func TestListAndUnreadCountAreScopedToOwner(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	owner := uuid.New()
	other := uuid.New()
	ctx := context.Background()

	for _, status := range []string{"PAID", "PROCESSING", "SHIPPED"} {
		if err := svc.NotifyOrderStatus(ctx, contracts.OrderStatusChange{UserID: owner, OrderNumber: "SV-A", Status: status}); err != nil {
			t.Fatalf("notify owner: %v", err)
		}
	}
	if err := svc.NotifyOrderStatus(ctx, contracts.OrderStatusChange{UserID: other, OrderNumber: "SV-B", Status: "PAID"}); err != nil {
		t.Fatalf("notify other: %v", err)
	}

	items, meta, err := svc.List(ctx, owner, 1, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 || meta.TotalItems != 3 || meta.PageSize != 2 {
		t.Fatalf("unexpected page: len=%d meta=%+v", len(items), meta)
	}
	if items[0].Type != string(entity.TypeOrderShipped) {
		t.Fatalf("newest notification first, got %s", items[0].Type)
	}
	for _, item := range items {
		if item.OrderNumber != "SV-A" {
			t.Fatalf("list leaked another member notification: %+v", item)
		}
	}

	count, err := svc.UnreadCount(ctx, owner)
	if err != nil {
		t.Fatalf("unread: %v", err)
	}
	if count.UnreadCount != 3 {
		t.Fatalf("unread=%d want 3", count.UnreadCount)
	}
}

func TestMarkReadEnforcesOwnershipAndIsIdempotent(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	owner := uuid.New()
	other := uuid.New()
	ctx := context.Background()

	if err := svc.NotifyOrderStatus(ctx, contracts.OrderStatusChange{UserID: owner, OrderNumber: "SV-A", Status: "PAID"}); err != nil {
		t.Fatalf("notify: %v", err)
	}
	var notificationID uuid.UUID
	for id := range repo.items {
		notificationID = id
	}

	_, err := svc.MarkRead(ctx, other, notificationID)
	assertKind(t, err, apperrors.KindNotFound)

	count, err := svc.UnreadCount(ctx, owner)
	if err != nil || count.UnreadCount != 1 {
		t.Fatalf("other member must not mark owner notification: count=%+v err=%v", count, err)
	}

	first, err := svc.MarkRead(ctx, owner, notificationID)
	if err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if !first.IsRead || first.ReadAt == nil {
		t.Fatalf("notification should be read: %+v", first)
	}
	second, err := svc.MarkRead(ctx, owner, notificationID)
	if err != nil {
		t.Fatalf("second mark read: %v", err)
	}
	if second.ReadAt == nil || !second.ReadAt.Equal(*first.ReadAt) {
		t.Fatalf("repeated mark read changed read_at")
	}

	count, err = svc.UnreadCount(ctx, owner)
	if err != nil || count.UnreadCount != 0 {
		t.Fatalf("unread=%+v err=%v", count, err)
	}

	_, err = svc.MarkRead(ctx, owner, uuid.Nil)
	assertKind(t, err, apperrors.KindValidation)
}

func TestMarkAllReadOnlyAffectsOwner(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	owner := uuid.New()
	other := uuid.New()
	ctx := context.Background()

	for _, status := range []string{"PAID", "PROCESSING"} {
		if err := svc.NotifyOrderStatus(ctx, contracts.OrderStatusChange{UserID: owner, OrderNumber: "SV-A", Status: status}); err != nil {
			t.Fatalf("notify owner: %v", err)
		}
	}
	if err := svc.NotifyOrderStatus(ctx, contracts.OrderStatusChange{UserID: other, OrderNumber: "SV-B", Status: "PAID"}); err != nil {
		t.Fatalf("notify other: %v", err)
	}

	result, err := svc.MarkAllRead(ctx, owner)
	if err != nil {
		t.Fatalf("mark all: %v", err)
	}
	if result.Updated != 2 {
		t.Fatalf("updated=%d want 2", result.Updated)
	}
	ownerCount, _ := svc.UnreadCount(ctx, owner)
	otherCount, _ := svc.UnreadCount(ctx, other)
	if ownerCount.UnreadCount != 0 || otherCount.UnreadCount != 1 {
		t.Fatalf("owner unread=%d other unread=%d", ownerCount.UnreadCount, otherCount.UnreadCount)
	}

	again, err := svc.MarkAllRead(ctx, owner)
	if err != nil || again.Updated != 0 {
		t.Fatalf("second mark all: %+v err=%v", again, err)
	}
}

type stubOrderReader struct {
	changes []contracts.OrderStatusChange
	err     error
}

func (s stubOrderReader) ListRecentNotifiable(context.Context, uuid.UUID, int) ([]contracts.OrderStatusChange, error) {
	return s.changes, s.err
}

func TestListRecoversMissedPaidNotification(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	owner := uuid.New()
	svc.SetRecovery(stubOrderReader{changes: []contracts.OrderStatusChange{{
		UserID: owner, OrderNumber: "SV-RECOVER", Status: "PAID",
	}}}, zerolog.Nop())

	items, meta, err := svc.List(context.Background(), owner, 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || meta.TotalItems != 1 || items[0].Type != string(entity.TypeOrderPaid) {
		t.Fatalf("recovered notifications=%+v meta=%+v", items, meta)
	}

	count, err := svc.UnreadCount(context.Background(), owner)
	if err != nil || count.UnreadCount != 1 {
		t.Fatalf("unread after recovery=%+v err=%v", count, err)
	}
}

func TestUnreadCountStillWorksWhenRecoveryFails(t *testing.T) {
	t.Parallel()

	repo := newMemoryNotificationRepo()
	svc := NewNotificationService(repo)
	owner := uuid.New()
	if err := svc.NotifyOrderStatus(context.Background(), contracts.OrderStatusChange{
		UserID: owner, OrderNumber: "SV-A", Status: "FAILED",
	}); err != nil {
		t.Fatalf("notify: %v", err)
	}
	svc.SetRecovery(stubOrderReader{err: errors.New("orders unavailable")}, zerolog.Nop())

	count, err := svc.UnreadCount(context.Background(), owner)
	if err != nil || count.UnreadCount != 1 {
		t.Fatalf("unread=%+v err=%v", count, err)
	}
}
