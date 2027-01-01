package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	ordercontracts "github.com/yuanthio/sneakvault/backend/internal/modules/order/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
)

type recordingOrderEmailer struct {
	mu      sync.Mutex
	intents []string
	changes []ordercontracts.OrderStatusEmailChange
	err     error
}

func (m *recordingOrderEmailer) RecordOrderEmailIntent(_ context.Context, _ uuid.UUID, _ uuid.UUID, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.intents = append(m.intents, status)
	return nil
}

func (m *recordingOrderEmailer) NotifyOrderEmail(_ context.Context, change ordercontracts.OrderStatusEmailChange) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.changes = append(m.changes, change)
	return m.err
}

func (m *recordingOrderEmailer) RetryUnsentOrderEmails(_ context.Context, _ string) error {
	return nil
}

func (m *recordingOrderEmailer) DescribeOrderEmail(_ context.Context, _ uuid.UUID, _ string) (ordercontracts.OrderEmailConfirmation, error) {
	return ordercontracts.OrderEmailConfirmation{State: "none"}, nil
}

func (m *recordingOrderEmailer) snapshot() ([]string, []ordercontracts.OrderStatusEmailChange) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.intents...), append([]ordercontracts.OrderStatusEmailChange(nil), m.changes...)
}

func TestWebhookEmailsPaymentOutcomeAndIgnoresMailFailure(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())
	mailer := &recordingOrderEmailer{err: errors.New("smtp unavailable")}
	svc.SetOrderMailer(mailer)

	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "120000",
		SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("webhook must succeed when email fails: %v", err)
	}
	svc.WaitOrderMail()
	if orders.byNumber[orderNumber].Status != entity.StatusPaid {
		t.Fatalf("status=%s want PAID", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 0 {
		t.Fatalf("paid webhook must not release stock, got %d", stock.released[variantID])
	}
	intents, got := mailer.snapshot()
	if len(intents) == 0 || intents[0] != string(entity.StatusPaid) {
		t.Fatalf("paid webhook must record email intent with the status change, intents=%v", intents)
	}
	if len(got) != 1 || got[0].Status != string(entity.StatusPaid) || got[0].OrderNumber != orderNumber {
		t.Fatalf("paid email=%+v", got)
	}

	mailer.err = nil
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("duplicate webhook: %v", err)
	}
	svc.WaitOrderMail()
	_, got = mailer.snapshot()
	if len(got) != 2 || got[1].Status != string(entity.StatusPaid) {
		t.Fatalf("duplicate webhook must retry the email sender, got %+v", got)
	}
	if stock.released[variantID] != 0 {
		t.Fatalf("retry must not release stock, got %d", stock.released[variantID])
	}
}

func TestWebhookExpireEmailsAndRestoresStockOnce(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(150_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())
	mailer := &recordingOrderEmailer{}
	svc.SetOrderMailer(mailer)

	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "202", GrossAmount: "150000",
		SignatureKey: "ok", TransactionStatus: "expire",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("expire: %v", err)
	}
	svc.WaitOrderMail()
	if orders.byNumber[orderNumber].Status != entity.StatusExpired {
		t.Fatalf("status=%s want EXPIRED", orders.byNumber[orderNumber].Status)
	}
	released := stock.released[variantID]
	_, got := mailer.snapshot()
	if len(got) != 1 || got[0].Status != string(entity.StatusExpired) {
		t.Fatalf("expire email=%+v", got)
	}

	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("duplicate expire: %v", err)
	}
	svc.WaitOrderMail()
	if stock.released[variantID] != released {
		t.Fatalf("duplicate expire released stock again: %d then %d", released, stock.released[variantID])
	}
}

func TestWebhookIgnoredStatusDoesNotEmail(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	mailer := &recordingOrderEmailer{}
	svc.SetOrderMailer(mailer)

	err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "201", GrossAmount: "120000",
		SignatureKey: "ok", TransactionStatus: "pending",
	})
	if err != nil {
		t.Fatalf("webhook: %v", err)
	}
	svc.WaitOrderMail()
	if _, got := mailer.snapshot(); len(got) != 0 {
		t.Fatalf("ignored webhook must not email, got %+v", got)
	}
}
