package integration_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	notificationcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	notificationrepo "github.com/yuanthio/sneakvault/backend/internal/modules/notification/repository"
	notificationservice "github.com/yuanthio/sneakvault/backend/internal/modules/notification/service"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func TestNotificationRepositoryOwnershipAndIdempotency(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	owner, _, _ := seedCheckoutFixture(t, store, 1)
	other, _, _ := seedCheckoutFixture(t, store, 1)

	svc := notificationservice.NewNotificationService(notificationrepo.NewNotificationRepository(store))
	orderNumber := "SV-NOTIFY-" + uuid.NewString()[:8]

	change := notificationcontracts.OrderStatusChange{UserID: owner, OrderNumber: orderNumber, Status: "PAID"}
	if err := svc.NotifyOrderStatus(ctx, change); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if err := svc.NotifyOrderStatus(ctx, change); err != nil {
		t.Fatalf("duplicate notify: %v", err)
	}
	if err := svc.NotifyOrderStatus(ctx, notificationcontracts.OrderStatusChange{
		UserID: owner, OrderNumber: orderNumber, Status: "PROCESSING",
	}); err != nil {
		t.Fatalf("processing notify: %v", err)
	}

	items, meta, err := svc.List(ctx, owner, 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 || meta.TotalItems != 2 {
		t.Fatalf("owner notifications=%d total=%d want 2", len(items), meta.TotalItems)
	}

	otherItems, otherMeta, err := svc.List(ctx, other, 1, 20)
	if err != nil {
		t.Fatalf("other list: %v", err)
	}
	if len(otherItems) != 0 || otherMeta.TotalItems != 0 {
		t.Fatalf("other member saw owner notifications")
	}

	notificationID := uuid.MustParse(items[0].ID)
	if _, err := svc.MarkRead(ctx, other, notificationID); err == nil {
		t.Fatal("other member must not mark owner notification")
	} else if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}

	count, err := svc.UnreadCount(ctx, owner)
	if err != nil || count.UnreadCount != 2 {
		t.Fatalf("unread=%+v err=%v", count, err)
	}

	marked, err := svc.MarkRead(ctx, owner, notificationID)
	if err != nil || !marked.IsRead {
		t.Fatalf("mark read: %+v err=%v", marked, err)
	}
	result, err := svc.MarkAllRead(ctx, owner)
	if err != nil || result.Updated != 1 {
		t.Fatalf("mark all: %+v err=%v", result, err)
	}
	count, err = svc.UnreadCount(ctx, owner)
	if err != nil || count.UnreadCount != 0 {
		t.Fatalf("unread after mark all=%+v err=%v", count, err)
	}
}

func TestNotificationWriteDoesNotAbortOrderTransaction(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	owner, _, _ := seedCheckoutFixture(t, store, 1)
	repo := notificationrepo.NewNotificationRepository(store)
	svc := notificationservice.NewNotificationService(repo)

	err := store.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Invalid user_id forces the notification insert to fail.
		err := svc.NotifyOrderStatus(txCtx, notificationcontracts.OrderStatusChange{
			UserID: uuid.New(), OrderNumber: "SV-MISSING-USER", Status: "PAID",
		})
		if err == nil {
			t.Fatal("expected notification insert to fail for unknown user")
		}
		var marker int
		return store.QuerierFromContext(txCtx).QueryRow(txCtx, `SELECT 1`).Scan(&marker)
	})
	if err != nil {
		t.Fatalf("order transaction was aborted by notification failure: %v", err)
	}

	count, err := svc.UnreadCount(ctx, owner)
	if err != nil || count.UnreadCount != 0 {
		t.Fatalf("unread=%+v err=%v", count, err)
	}
}
