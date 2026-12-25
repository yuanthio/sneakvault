package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func newCancelFulfillmentService(orders *memoryOrderRepo, catalog *memoryCatalog) *OrderService {
	return newCancelFulfillmentServiceWithSnap(orders, catalog, &stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}})
}

func newCancelFulfillmentServiceWithSnap(orders *memoryOrderRepo, catalog *memoryCatalog, snap *stubSnap) *OrderService {
	return NewOrderService(
		orders,
		stubAddressReader{},
		stubUserReader{user: &memberentity.User{}},
		catalog,
		catalog,
		nil,
		snap,
		zeroShippingRates(),
		passthroughTX{},
		zerolog.Nop(),
	)
}

func seedReservedPendingOrder(t *testing.T, orders *memoryOrderRepo, catalog *memoryCatalog, userID uuid.UUID, quantity, startingStock int) (uuid.UUID, string) {
	t.Helper()

	variantID := uuid.New()
	catalog.add(variantID, "Air Max", "42", 100_000, startingStock, true)
	if err := catalog.ReserveStock(context.Background(), variantID, quantity); err != nil {
		t.Fatalf("reserve: %v", err)
	}

	orderNumber := "SV-CANCEL-" + uuid.NewString()[:8]
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: orderNumber,
		UserID:      userID,
		TotalAmount: int64(quantity) * 100_000,
		Status:      entity.StatusPending,
		SnapToken:   "snap-token",
		Items: []entity.OrderItem{{
			ProductVariantID:    variantID,
			ProductNameSnapshot: "Air Max",
			SizeSnapshot:        "42",
			UnitPrice:           100_000,
			Quantity:            quantity,
			Subtotal:            int64(quantity) * 100_000,
		}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	return variantID, orderNumber
}

func TestCancelPendingOrderRestoresStock(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 2, 5)
	snap := &stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}}
	svc := newCancelFulfillmentServiceWithSnap(orders, catalog, snap)

	detail, err := svc.Cancel(context.Background(), owner, orderNumber)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if detail.Status != string(entity.StatusCancelled) || detail.CanCancel || detail.CanContinuePay {
		t.Fatalf("cancelled detail=%#v", detail)
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("stock restored=%d want 5", catalog.stock[variantID])
	}
	if snap.expireCalls != 1 || len(snap.expiredOrderIDs) != 1 || snap.expiredOrderIDs[0] != orderNumber {
		t.Fatalf("expected Midtrans expire for %s, got calls=%d ids=%v", orderNumber, snap.expireCalls, snap.expiredOrderIDs)
	}
}

func TestCancelPendingOrderIsIdempotent(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 2, 5)
	snap := &stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}}
	svc := newCancelFulfillmentServiceWithSnap(orders, catalog, snap)

	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("first cancel: %v", err)
	}
	detail, err := svc.Cancel(context.Background(), owner, orderNumber)
	if err != nil {
		t.Fatalf("second cancel: %v", err)
	}
	if detail.Status != string(entity.StatusCancelled) {
		t.Fatalf("status=%s", detail.Status)
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("idempotent cancel must not restore stock twice, got %d", catalog.stock[variantID])
	}
	if snap.expireCalls != 1 {
		t.Fatalf("idempotent cancel must not expire Midtrans twice, got %d", snap.expireCalls)
	}
}

func TestCancelKeepsPendingWhenMidtransExpireFails(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 4)
	svc := newCancelFulfillmentServiceWithSnap(orders, catalog, &stubSnap{expireErr: errors.New("midtrans down")})

	_, err := svc.Cancel(context.Background(), owner, orderNumber)
	if err == nil {
		t.Fatal("expected expire failure")
	}
	order, lookupErr := orders.GetByOrderNumber(context.Background(), orderNumber)
	if lookupErr != nil {
		t.Fatalf("lookup: %v", lookupErr)
	}
	if order.Status != entity.StatusPending {
		t.Fatalf("status=%s want PENDING", order.Status)
	}
	if catalog.stock[variantID] != 3 {
		t.Fatalf("failed expire must keep reserved stock, got %d", catalog.stock[variantID])
	}
}

func TestCancelRejectsWhenMidtransAlreadyPaid(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 4)
	svc := newCancelFulfillmentServiceWithSnap(orders, catalog, &stubSnap{
		expireErr: apperrors.Conflict("only pending orders can be cancelled"),
	})

	_, err := svc.Cancel(context.Background(), owner, orderNumber)
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict when Midtrans already paid, got %#v", err)
	}
	order, lookupErr := orders.GetByOrderNumber(context.Background(), orderNumber)
	if lookupErr != nil {
		t.Fatalf("lookup: %v", lookupErr)
	}
	if order.Status != entity.StatusPending {
		t.Fatalf("status=%s want PENDING until webhook marks PAID", order.Status)
	}
	if catalog.stock[variantID] != 3 {
		t.Fatalf("already-paid cancel must keep reserved stock, got %d", catalog.stock[variantID])
	}
}

func TestCancelRejectsForeignOwnerAndNonPending(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	other := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 4)
	svc := newCancelFulfillmentService(orders, catalog)

	_, err := svc.Cancel(context.Background(), other, orderNumber)
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindForbidden {
		t.Fatalf("expected forbidden, got %#v", err)
	}
	if catalog.stock[variantID] != 3 {
		t.Fatalf("foreign cancel must keep reserved stock, got %d", catalog.stock[variantID])
	}

	if err := orders.UpdateStatus(context.Background(), mustOrderID(t, orders, orderNumber), entity.StatusPaid); err != nil {
		t.Fatalf("mark paid: %v", err)
	}
	_, err = svc.Cancel(context.Background(), owner, orderNumber)
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict for paid cancel, got %#v", err)
	}
	if catalog.stock[variantID] != 3 {
		t.Fatalf("paid cancel must not restore stock, got %d", catalog.stock[variantID])
	}
}

func TestFulfillmentAdvancesSequentiallyAndRequiresTracking(t *testing.T) {
	t.Parallel()

	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	orderNumber := "SV-FULFILL-1"
	if err := orders.Create(context.Background(), &entity.Order{
		ID:          uuid.New(),
		OrderNumber: orderNumber,
		UserID:      uuid.New(),
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	svc := newCancelFulfillmentService(orders, catalog)

	_, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "SHIPPED", TrackingNumber: "JX123"})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected skip conflict, got %#v", err)
	}

	processing, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "PROCESSING"})
	if err != nil || processing.Status != string(entity.StatusProcessing) {
		t.Fatalf("processing: %#v err=%v", processing, err)
	}

	_, err = svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "SHIPPED"})
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected tracking validation, got %#v", err)
	}

	_, err = svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{
		Status:         "SHIPPED",
		TrackingNumber: strings.Repeat("A", 65),
	})
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected tracking length validation, got %#v", err)
	}

	shipped, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{
		Status:         "SHIPPED",
		TrackingNumber: " JX-9988 ",
	})
	if err != nil || shipped.Status != string(entity.StatusShipped) || shipped.TrackingNumber != "JX-9988" || shipped.ShippedAt == nil {
		t.Fatalf("shipped: %#v err=%v", shipped, err)
	}

	delivered, err := svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "DELIVERED"})
	if err != nil || delivered.Status != string(entity.StatusDelivered) || delivered.TrackingNumber != "JX-9988" {
		t.Fatalf("delivered: %#v err=%v", delivered, err)
	}

	_, err = svc.UpdateFulfillment(context.Background(), orderNumber, dto.FulfillmentRequest{Status: "PROCESSING"})
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected regress conflict, got %#v", err)
	}
}

func mustOrderID(t *testing.T, orders *memoryOrderRepo, orderNumber string) uuid.UUID {
	t.Helper()
	order, err := orders.GetByOrderNumber(context.Background(), orderNumber)
	if err != nil {
		t.Fatalf("lookup %s: %v", orderNumber, err)
	}
	return order.ID
}
