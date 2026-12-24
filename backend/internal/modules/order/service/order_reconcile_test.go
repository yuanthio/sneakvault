package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
)

func TestGetReconcilesPendingOrder(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PENDING-RECONCILE",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	snap := &stubSnap{}
	snap.onReconcile = func(orderNumber string) {
		for _, stored := range orders.orders {
			if stored.OrderNumber == orderNumber {
				stored.Status = entity.StatusPaid
			}
		}
	}
	svc := newCancelFulfillmentServiceWithSnap(orders, newMemoryCatalog(), snap)

	detail, err := svc.Get(context.Background(), owner, order.OrderNumber)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if snap.reconcileCalls != 1 || detail.Status != string(entity.StatusPaid) {
		t.Fatalf("status=%s reconcileCalls=%d", detail.Status, snap.reconcileCalls)
	}
}

func TestGetReturnsLocalOrderWhenReconcileFails(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PENDING-LOCAL",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	snap := &stubSnap{reconcileErr: errors.New("midtrans unavailable")}
	svc := newCancelFulfillmentServiceWithSnap(orders, newMemoryCatalog(), snap)

	detail, err := svc.Get(context.Background(), owner, order.OrderNumber)
	if err != nil {
		t.Fatalf("get must succeed when midtrans is down: %v", err)
	}
	if detail.Status != string(entity.StatusPending) {
		t.Fatalf("status=%s", detail.Status)
	}
}

func TestGetDoesNotReconcileAnotherMembersOrder(t *testing.T) {
	t.Parallel()

	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PENDING-OTHER",
		UserID:      uuid.New(),
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	snap := &stubSnap{}
	svc := newCancelFulfillmentServiceWithSnap(orders, newMemoryCatalog(), snap)
	if _, err := svc.Get(context.Background(), uuid.New(), order.OrderNumber); err == nil {
		t.Fatal("expected forbidden")
	}
	if snap.reconcileCalls != 0 {
		t.Fatalf("reconcileCalls=%d", snap.reconcileCalls)
	}
}

func TestListReconcilesPendingOrders(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-LIST-PENDING",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
		SnapToken:   "tok",
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	snap := &stubSnap{}
	snap.onReconcile = func(orderNumber string) {
		for _, stored := range orders.orders {
			if stored.OrderNumber == orderNumber {
				stored.Status = entity.StatusPaid
			}
		}
	}
	svc := newCancelFulfillmentServiceWithSnap(orders, newMemoryCatalog(), snap)

	list, _, err := svc.List(context.Background(), owner, 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if snap.reconcileCalls != 1 || len(list) != 1 || list[0].Status != string(entity.StatusPaid) || list[0].CanContinuePay {
		t.Fatalf("list=%#v reconcileCalls=%d", list, snap.reconcileCalls)
	}
}

func TestGetAdminReconcilesPendingOrder(t *testing.T) {
	t.Parallel()

	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-ADMIN-RECONCILE",
		UserID:      uuid.New(),
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
		SnapToken:   "secret-snap-token",
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	snap := &stubSnap{}
	snap.onReconcile = func(orderNumber string) {
		for _, stored := range orders.orders {
			if stored.OrderNumber == orderNumber {
				stored.Status = entity.StatusPaid
			}
		}
	}
	svc := newCancelFulfillmentServiceWithSnap(orders, newMemoryCatalog(), snap)

	detail, err := svc.GetAdmin(context.Background(), order.OrderNumber)
	if err != nil {
		t.Fatalf("admin get: %v", err)
	}
	if snap.reconcileCalls != 1 || detail.Status != string(entity.StatusPaid) {
		t.Fatalf("status=%s reconcileCalls=%d", detail.Status, snap.reconcileCalls)
	}
	if detail.SnapToken != "" {
		t.Fatal("admin detail must omit Snap credentials")
	}
}
