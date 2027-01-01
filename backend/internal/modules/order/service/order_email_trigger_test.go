package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
)

type recordingOrderEmailer struct {
	mu      sync.Mutex
	intents []string
	changes []contracts.OrderStatusEmailChange
	retries []string
	err     error
}

func (m *recordingOrderEmailer) RecordOrderEmailIntent(_ context.Context, _ uuid.UUID, _ uuid.UUID, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.intents = append(m.intents, status)
	return nil
}

func (m *recordingOrderEmailer) NotifyOrderEmail(_ context.Context, change contracts.OrderStatusEmailChange) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.changes = append(m.changes, change)
	return m.err
}

func (m *recordingOrderEmailer) RetryUnsentOrderEmails(_ context.Context, orderNumber string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.retries = append(m.retries, orderNumber)
	return m.err
}

func (m *recordingOrderEmailer) DescribeOrderEmail(_ context.Context, _ uuid.UUID, _ string) (contracts.OrderEmailConfirmation, error) {
	return contracts.OrderEmailConfirmation{State: "none"}, nil
}

func (m *recordingOrderEmailer) snapshot() ([]string, []contracts.OrderStatusEmailChange, []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	intents := append([]string(nil), m.intents...)
	changes := append([]contracts.OrderStatusEmailChange(nil), m.changes...)
	retries := append([]string(nil), m.retries...)
	return intents, changes, retries
}

func TestCancelEmailsOwnerAndIgnoresMailFailure(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 1, 3)
	svc := newCancelFulfillmentService(orders, catalog)
	mailer := &recordingOrderEmailer{err: errors.New("smtp unavailable")}
	svc.SetOrderMailer(mailer)

	detail, err := svc.Cancel(context.Background(), owner, orderNumber)
	if err != nil {
		t.Fatalf("cancel must succeed when email fails: %v", err)
	}
	svc.WaitOrderMail()
	if detail.Status != string(entity.StatusCancelled) || catalog.stock[variantID] != 3 {
		t.Fatalf("cancel outcome changed: status=%s stock=%d", detail.Status, catalog.stock[variantID])
	}
	intents, changes, _ := mailer.snapshot()
	if len(intents) == 0 || intents[0] != string(entity.StatusCancelled) {
		t.Fatalf("cancel must record email intent with the status change, intents=%v", intents)
	}
	if len(changes) != 1 || changes[0].Status != string(entity.StatusCancelled) || changes[0].OrderNumber != orderNumber {
		t.Fatalf("cancel email=%+v", changes)
	}
}

func TestFulfillmentEmailsShippedAndDeliveredButNotProcessing(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	orderNumber := "SV-FULFILL-EMAIL"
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
	mailer := &recordingOrderEmailer{}
	svc.SetOrderMailer(mailer)

	steps := []dto.FulfillmentRequest{
		{Status: "PROCESSING"},
		{Status: "SHIPPED", TrackingNumber: "JX-1"},
		{Status: "DELIVERED"},
	}
	for _, step := range steps {
		if _, err := svc.UpdateFulfillment(context.Background(), orderNumber, step); err != nil {
			t.Fatalf("fulfillment %s: %v", step.Status, err)
		}
	}
	svc.WaitOrderMail()
	intents, changes, _ := mailer.snapshot()
	if len(changes) != 2 {
		t.Fatalf("emails=%d want 2", len(changes))
	}
	gotIntent := map[string]bool{}
	for _, status := range intents {
		gotIntent[status] = true
	}
	if !gotIntent[string(entity.StatusShipped)] || !gotIntent[string(entity.StatusDelivered)] {
		t.Fatalf("fulfillment must record shipped and delivered email intent, intents=%v", intents)
	}
	if gotIntent[string(entity.StatusProcessing)] {
		t.Fatalf("processing must not record email intent, intents=%v", intents)
	}
	got := map[string]contracts.OrderStatusEmailChange{}
	for _, change := range changes {
		got[change.Status] = change
	}
	shipped, ok := got[string(entity.StatusShipped)]
	if !ok || shipped.TrackingNumber != "JX-1" {
		t.Fatalf("shipped email=%+v", changes)
	}
	if _, ok := got[string(entity.StatusDelivered)]; !ok {
		t.Fatalf("delivered email missing: %+v", changes)
	}
	if _, ok := got[string(entity.StatusProcessing)]; ok {
		t.Fatalf("processing must not email: %+v", changes)
	}
}

func TestGetOrderRetriesUnsentEmailWithoutCreatingHistoricalMail(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PAID-EMAIL-RETRY",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}
	svc := newCancelFulfillmentService(orders, newMemoryCatalog())
	mailer := &recordingOrderEmailer{}
	svc.SetOrderMailer(mailer)

	detail, err := svc.Get(context.Background(), owner, order.OrderNumber)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if detail.EmailConfirmation == nil || detail.EmailConfirmation.State != "none" {
		t.Fatalf("historical order must not claim an email confirmation, got %+v", detail.EmailConfirmation)
	}
	svc.WaitOrderMail()
	_, changes, retries := mailer.snapshot()
	if len(changes) != 0 {
		t.Fatalf("order read must not create a new status email, got %+v", changes)
	}
	if len(retries) != 1 || retries[0] != order.OrderNumber {
		t.Fatalf("retries=%v", retries)
	}
}
