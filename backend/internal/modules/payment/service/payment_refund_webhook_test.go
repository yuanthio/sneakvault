package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
)

type stubRefundNotifications struct {
	calls       int
	orderNumber string
	gross       string
}

func (s *stubRefundNotifications) HandleRefundNotification(_ context.Context, orderNumber, grossAmount string) error {
	s.calls++
	s.orderNumber = orderNumber
	s.gross = grossAmount
	return nil
}

func TestRefundWebhookDoesNotChangeDeliveredOrder(t *testing.T) {
	orderID := uuid.New()
	orders := &memoryOrders{byNumber: map[string]*entity.Order{}}
	orders.byNumber["SV-REFUND-1"] = &entity.Order{
		ID:          orderID,
		OrderNumber: "SV-REFUND-1",
		UserID:      uuid.New(),
		Status:      entity.StatusDelivered,
		TotalAmount: 115_000,
	}
	svc := NewPaymentService(&fakeGateway{}, fakeVerifier{ok: true}, orders, &memoryStock{released: map[uuid.UUID]int{}}, passthroughTX{}, zerolog.Nop())
	refunds := &stubRefundNotifications{}
	svc.SetRefundNotifications(refunds)

	err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID:           "SV-REFUND-1",
		StatusCode:        "200",
		GrossAmount:       "115000",
		SignatureKey:      "sig",
		TransactionStatus: "partial_refund",
	})
	if err != nil {
		t.Fatalf("webhook: %v", err)
	}
	if refunds.calls != 1 || refunds.orderNumber != "SV-REFUND-1" || refunds.gross != "115000" {
		t.Fatalf("refund handler=%#v", refunds)
	}
	if orders.byNumber["SV-REFUND-1"].Status != entity.StatusDelivered {
		t.Fatalf("order status=%s", orders.byNumber["SV-REFUND-1"].Status)
	}
}
