package service

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"

	notificationcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
)

type recordingNotifier struct {
	changes []notificationcontracts.OrderStatusChange
	err     error
}

func (n *recordingNotifier) NotifyOrderStatus(_ context.Context, change notificationcontracts.OrderStatusChange) error {
	n.changes = append(n.changes, change)
	return n.err
}

func TestWebhookNotifiesEachPaymentOutcomeAndRetriesDuplicate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		transactionStatus string
		want              entity.Status
	}{
		{transactionStatus: "settlement", want: entity.StatusPaid},
		{transactionStatus: "expire", want: entity.StatusExpired},
		{transactionStatus: "cancel", want: entity.StatusCancelled},
		{transactionStatus: "deny", want: entity.StatusFailed},
	}
	for _, tc := range cases {
		t.Run(tc.transactionStatus, func(t *testing.T) {
			t.Parallel()
			orders, _, orderNumber := seedPendingOrder(120_000)
			svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
			notifier := &recordingNotifier{}
			svc.SetNotifier(notifier)

			note := paymentdto.MidtransNotification{
				OrderID: orderNumber, StatusCode: "200", GrossAmount: "120000",
				SignatureKey: "ok", TransactionStatus: tc.transactionStatus, PaymentType: "qris",
			}
			if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
				t.Fatalf("webhook: %v", err)
			}
			if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
				t.Fatalf("duplicate webhook: %v", err)
			}
			if len(notifier.changes) != 2 {
				t.Fatalf("notifications=%d want 2", len(notifier.changes))
			}
			order := orders.byNumber[orderNumber]
			for _, got := range notifier.changes {
				if got.Status != string(tc.want) || got.UserID != order.UserID || got.OrderNumber != orderNumber {
					t.Fatalf("unexpected notification: %+v", got)
				}
			}
		})
	}
}

func TestWebhookSucceedsWhenNotifierFails(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	notifier := &recordingNotifier{err: errors.New("notification store down")}
	svc.SetNotifier(notifier)

	err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "120000",
		SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
	})
	if err != nil {
		t.Fatalf("webhook must succeed when notification fails: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPaid {
		t.Fatalf("status=%s want PAID", orders.byNumber[orderNumber].Status)
	}
	if len(notifier.changes) != 1 {
		t.Fatalf("notifications=%d want 1", len(notifier.changes))
	}
}

func TestWebhookRetryRecoversMissedNotification(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())
	notifier := &recordingNotifier{err: errors.New("notification store down")}
	svc.SetNotifier(notifier)

	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "120000",
		SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("webhook: %v", err)
	}
	notifier.err = nil
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("retry webhook: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPaid {
		t.Fatalf("status=%s want PAID", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 0 {
		t.Fatalf("retry must not release stock, got %d", stock.released[variantID])
	}
	if len(notifier.changes) != 2 || notifier.changes[1].Status != string(entity.StatusPaid) {
		t.Fatalf("retry must attempt notification again, got %+v", notifier.changes)
	}
}

func TestWebhookIgnoredStatusDoesNotNotify(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	notifier := &recordingNotifier{}
	svc.SetNotifier(notifier)

	err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "201", GrossAmount: "120000",
		SignatureKey: "ok", TransactionStatus: "pending",
	})
	if err != nil {
		t.Fatalf("webhook: %v", err)
	}
	if len(notifier.changes) != 0 {
		t.Fatalf("ignored webhook must not notify, got %+v", notifier.changes)
	}
}
