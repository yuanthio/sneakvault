package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	notificationcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
)

type recordingNotifier struct {
	changes []notificationcontracts.OrderStatusChange
	err     error
}

func (n *recordingNotifier) NotifyOrderStatus(_ context.Context, change notificationcontracts.OrderStatusChange) error {
	n.changes = append(n.changes, change)
	return n.err
}

func TestCancelNotifiesOwnerAndRetriesOnRepeat(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	_, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 3)
	svc := newCancelFulfillmentService(orders, catalog)
	notifier := &recordingNotifier{}
	svc.SetNotifier(notifier)

	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("idempotent cancel: %v", err)
	}
	if len(notifier.changes) != 2 {
		t.Fatalf("notifications=%d want 2", len(notifier.changes))
	}
	for _, got := range notifier.changes {
		if got.UserID != owner || got.OrderNumber != orderNumber || got.Status != string(entity.StatusCancelled) {
			t.Fatalf("unexpected notification: %+v", got)
		}
	}
}

func TestCancelRetryRecoversMissedNotification(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	_, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 3)
	svc := newCancelFulfillmentService(orders, catalog)
	notifier := &recordingNotifier{err: errors.New("notification store down")}
	svc.SetNotifier(notifier)

	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	notifier.err = nil
	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("retry cancel: %v", err)
	}
	if len(notifier.changes) != 2 || notifier.changes[1].Status != string(entity.StatusCancelled) {
		t.Fatalf("retry must attempt notification again, got %+v", notifier.changes)
	}
}

func TestCancelRejectedDoesNotNotify(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	_, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 3)
	svc := newCancelFulfillmentService(orders, catalog)
	notifier := &recordingNotifier{}
	svc.SetNotifier(notifier)

	if _, err := svc.Cancel(context.Background(), uuid.New(), orderNumber); err == nil {
		t.Fatal("expected foreign cancel to fail")
	}
	if len(notifier.changes) != 0 {
		t.Fatalf("rejected cancel must not notify, got %+v", notifier.changes)
	}
}

func TestFulfillmentNotifiesEachStepAndIgnoresNotifierFailure(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	orderNumber := "SV-FULFILL-NOTIFY"
	if err := orders.Create(context.Background(), &entity.Order{
		ID:          uuid.New(),
		OrderNumber: orderNumber,
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	svc := newCancelFulfillmentService(orders, catalog)
	notifier := &recordingNotifier{err: errors.New("notification store down")}
	svc.SetNotifier(notifier)

	steps := []dto.FulfillmentRequest{
		{Status: "PROCESSING"},
		{Status: "SHIPPED", TrackingNumber: "JX-1"},
		{Status: "DELIVERED"},
	}
	for _, step := range steps {
		detail, err := svc.UpdateFulfillment(context.Background(), orderNumber, step)
		if err != nil {
			t.Fatalf("fulfillment %s: %v", step.Status, err)
		}
		if detail.Status != step.Status {
			t.Fatalf("status=%s want %s", detail.Status, step.Status)
		}
	}
	if len(notifier.changes) != 3 {
		t.Fatalf("notifications=%d want 3", len(notifier.changes))
	}
	want := []string{"PROCESSING", "SHIPPED", "DELIVERED"}
	for i, status := range want {
		if notifier.changes[i].Status != status || notifier.changes[i].UserID != owner {
			t.Fatalf("step %d notification=%+v", i, notifier.changes[i])
		}
	}
	if notifier.changes[1].TrackingNumber != "JX-1" {
		t.Fatalf("shipped tracking=%q", notifier.changes[1].TrackingNumber)
	}

	if _, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "PROCESSING"}); err == nil {
		t.Fatal("expected regress conflict")
	}
	if len(notifier.changes) != 3 {
		t.Fatalf("rejected fulfillment must not notify")
	}
}

func TestFulfillmentRepeatRecoversMissedNotification(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	orderNumber := "SV-FULFILL-RETRY"
	if err := orders.Create(context.Background(), &entity.Order{
		ID:          uuid.New(),
		OrderNumber: orderNumber,
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	svc := newCancelFulfillmentService(orders, catalog)
	notifier := &recordingNotifier{err: errors.New("notification store down")}
	svc.SetNotifier(notifier)

	if _, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "PROCESSING"}); err != nil {
		t.Fatalf("processing: %v", err)
	}
	shipped, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{
		Status: "SHIPPED", TrackingNumber: "JX-1",
	})
	if err != nil || shipped.TrackingNumber != "JX-1" || shipped.ShippedAt == nil {
		t.Fatalf("shipped: %#v err=%v", shipped, err)
	}
	shippedAt := *shipped.ShippedAt

	notifier.err = nil
	repeated, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "SHIPPED"})
	if err != nil {
		t.Fatalf("repeat shipped: %v", err)
	}
	if repeated.Status != string(entity.StatusShipped) || repeated.TrackingNumber != "JX-1" || repeated.ShippedAt == nil || !repeated.ShippedAt.Equal(shippedAt) {
		t.Fatalf("repeat must keep shipment data: %#v", repeated)
	}
	if len(notifier.changes) != 3 {
		t.Fatalf("notifications=%d want 3", len(notifier.changes))
	}
	last := notifier.changes[2]
	if last.Status != string(entity.StatusShipped) || last.TrackingNumber != "JX-1" || last.UserID != owner {
		t.Fatalf("recovery notification=%+v", last)
	}

	if _, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "PROCESSING"}); err == nil {
		t.Fatal("expected regress conflict")
	}
	if len(notifier.changes) != 3 {
		t.Fatalf("regress must not notify")
	}
}

func TestCancelSucceedsWhenNotifierFails(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 3)
	svc := newCancelFulfillmentService(orders, catalog)
	svc.SetNotifier(&recordingNotifier{err: errors.New("notification store down")})

	detail, err := svc.Cancel(context.Background(), owner, orderNumber)
	if err != nil {
		t.Fatalf("cancel must succeed when notification fails: %v", err)
	}
	if detail.Status != string(entity.StatusCancelled) || catalog.stock[variantID] != 3 {
		t.Fatalf("cancel outcome changed: status=%s stock=%d", detail.Status, catalog.stock[variantID])
	}
}

func TestCheckoutSnapFailureNotifiesFailed(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()
	catalog := newMemoryCatalog()
	catalog.add(variantID, "Gazelle", "41", 800_000, 4, true)
	orders := newMemoryOrderRepo()

	svc := NewOrderService(
		orders,
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl", City: "Jkt", PostalCode: "10110"}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{err: errors.New("midtrans down")},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)
	notifier := &recordingNotifier{}
	svc.SetNotifier(notifier)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
	})
	if err == nil {
		t.Fatal("expected snap failure")
	}
	if len(notifier.changes) != 1 || notifier.changes[0].Status != string(entity.StatusFailed) || notifier.changes[0].UserID != userID {
		t.Fatalf("expected one FAILED notification, got %+v", notifier.changes)
	}

	okSvc := NewOrderService(
		newMemoryOrderRepo(),
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID}},
		stubUserReader{user: &memberentity.User{ID: userID}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)
	pendingNotifier := &recordingNotifier{}
	okSvc.SetNotifier(pendingNotifier)
	if _, err := okSvc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
	}); err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if len(pendingNotifier.changes) != 0 {
		t.Fatalf("pending checkout must not notify, got %+v", pendingNotifier.changes)
	}
}

func TestGetOrderRecoversMissedPaidNotification(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PAID-RECOVER",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	svc := newCancelFulfillmentService(orders, newMemoryCatalog())
	notifier := &recordingNotifier{}
	svc.SetNotifier(notifier)

	if _, err := svc.Get(context.Background(), owner, order.OrderNumber); err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(notifier.changes) != 1 || notifier.changes[0].Status != string(entity.StatusPaid) {
		t.Fatalf("expected paid recovery, got %+v", notifier.changes)
	}

	pending := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PENDING-RECOVER",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
	}
	if err := orders.Create(context.Background(), pending); err != nil {
		t.Fatalf("seed pending: %v", err)
	}
	if _, err := svc.Get(context.Background(), owner, pending.OrderNumber); err != nil {
		t.Fatalf("get pending: %v", err)
	}
	if len(notifier.changes) != 1 {
		t.Fatalf("pending get must not notify, got %+v", notifier.changes)
	}
}
