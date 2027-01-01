package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	catalogentity "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type fakeLookup struct {
	found  bool
	amount int64
	err    error
}

type fakeRefundGateway struct {
	attempt      midtrans.RefundAttempt
	lookupFound  bool
	lookupAmount int64
	lookupErr    error
	lookups      []fakeLookup
	lookupCalls  int
	refundCalls  int
	lastAmount   int64
	lastKey      string
	keys         []string
}

func (f *fakeRefundGateway) RefundTransaction(_ context.Context, req midtrans.RefundRequest) midtrans.RefundAttempt {
	f.refundCalls++
	f.lastAmount = req.Amount
	f.lastKey = req.RefundKey
	f.keys = append(f.keys, req.RefundKey)
	if f.attempt.Kind == "" {
		return midtrans.RefundAttempt{Kind: midtrans.RefundAttemptSucceeded, RefundKey: req.RefundKey, Amount: req.Amount}
	}
	attempt := f.attempt
	if attempt.RefundKey == "" {
		attempt.RefundKey = req.RefundKey
	}
	if attempt.Amount == 0 {
		attempt.Amount = req.Amount
	}
	return attempt
}

func (f *fakeRefundGateway) LookupRefundKey(_ context.Context, _, refundKey string) (bool, int64, error) {
	f.lookupCalls++
	if len(f.lookups) > 0 {
		idx := f.lookupCalls - 1
		if idx >= len(f.lookups) {
			idx = len(f.lookups) - 1
		}
		row := f.lookups[idx]
		return row.found, row.amount, row.err
	}
	if f.lookupErr != nil {
		return false, 0, f.lookupErr
	}
	if f.lookupFound {
		amount := f.lookupAmount
		if amount == 0 {
			amount = f.lastAmount
		}
		return true, amount, nil
	}
	_ = refundKey
	return false, 0, nil
}

type returnFixture struct {
	orders  *memoryOrderRepo
	returns *memoryReturnRepo
	catalog *memoryCatalog
	gateway *fakeRefundGateway
	svc     *ReturnService
	owner   uuid.UUID
	admin   uuid.UUID
	order   *entity.Order
	item    entity.OrderItem
}

func newReturnFixture(t *testing.T, paymentType string, qty int, unitPrice, discount, shipping int64) *returnFixture {
	t.Helper()
	orders := newMemoryOrderRepo()
	returns := newMemoryReturnRepo()
	catalog := newMemoryCatalog()
	gateway := &fakeRefundGateway{}
	owner := uuid.New()
	productID := uuid.New()
	variantID := uuid.New()
	catalog.variants[variantID] = &catalogcontracts.SellableVariant{
		Variant:      catalogentity.ProductVariant{ID: variantID, ProductID: productID, Size: "42", Stock: 5},
		ProductID:    productID,
		ProductName:  "Air Max",
		UnitPrice:    unitPrice,
		IsActive:     true,
		IsStorefront: true,
	}
	catalog.stock[variantID] = 5

	delivered := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)
	subtotal := unitPrice * int64(qty)
	order := &entity.Order{
		ID:             uuid.New(),
		OrderNumber:    "SV-RET-" + uuid.NewString()[:8],
		UserID:         owner,
		ItemsSubtotal:  subtotal,
		ShippingFee:    shipping,
		DiscountAmount: discount,
		TotalAmount:    subtotal - discount + shipping,
		Status:         entity.StatusDelivered,
		PaymentType:    paymentType,
		DeliveredAt:    &delivered,
		Items: []entity.OrderItem{{
			ID:                  uuid.New(),
			ProductVariantID:    variantID,
			ProductID:           productID,
			ProductNameSnapshot: "Air Max",
			SizeSnapshot:        "42",
			UnitPrice:           unitPrice,
			Quantity:            qty,
			Subtotal:            subtotal,
		}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}
	stored, _ := orders.GetByOrderNumber(context.Background(), order.OrderNumber)
	svc := NewReturnService(orders, returns, catalog, catalog, gateway, passthroughTX{}, zerolog.Nop())
	svc.now = func() time.Time { return delivered.Add(24 * time.Hour) }
	return &returnFixture{
		orders: orders, returns: returns, catalog: catalog, gateway: gateway, svc: svc,
		owner: owner, admin: uuid.New(), order: stored, item: stored.Items[0],
	}
}

func (f *returnFixture) createReturn(t *testing.T, qty int) *dto.ReturnResponse {
	t.Helper()
	created, err := f.svc.Create(context.Background(), f.owner, f.order.OrderNumber, dto.CreateReturnRequest{
		Type:   "RETURN",
		Reason: "size does not fit well",
		Items:  []dto.ReturnItemRequest{{OrderItemID: f.item.ID.String(), Quantity: qty}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return created
}

func TestCreateReturnRejectsClosedWindowAndExcessQuantity(t *testing.T) {
	f := newReturnFixture(t, "qris", 2, 100_000, 0, 15_000)
	f.svc.now = func() time.Time { return f.order.DeliveredAt.Add(entity.ReturnWindow + time.Second) }
	_, err := f.svc.Create(context.Background(), f.owner, f.order.OrderNumber, dto.CreateReturnRequest{
		Type: "RETURN", Reason: "size does not fit well",
		Items: []dto.ReturnItemRequest{{OrderItemID: f.item.ID.String(), Quantity: 1}},
	})
	assertKind(t, err, apperrors.KindConflict)

	f.svc.now = func() time.Time { return f.order.DeliveredAt.Add(time.Hour) }
	_, err = f.svc.Create(context.Background(), f.owner, f.order.OrderNumber, dto.CreateReturnRequest{
		Type: "RETURN", Reason: "size does not fit well",
		Items: []dto.ReturnItemRequest{{OrderItemID: f.item.ID.String(), Quantity: 3}},
	})
	assertKind(t, err, apperrors.KindConflict)

	f.createReturn(t, 1)
	_, err = f.svc.Create(context.Background(), f.owner, f.order.OrderNumber, dto.CreateReturnRequest{
		Type: "RETURN", Reason: "size does not fit well",
		Items: []dto.ReturnItemRequest{{OrderItemID: f.item.ID.String(), Quantity: 2}},
	})
	assertKind(t, err, apperrors.KindConflict)
}

func TestApproveRejectReceiveAndManualRefund(t *testing.T) {
	f := newReturnFixture(t, "bank_transfer", 1, 120_000, 20_000, 10_000)
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)

	rejected, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{
		Status: "REJECTED", AdminNote: "barang tidak sesuai foto",
	})
	if err != nil || rejected.Status != "REJECTED" {
		t.Fatalf("reject: %#v err=%v", rejected, err)
	}

	created = f.createReturn(t, 1)
	returnID = uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil || approved.Status != "APPROVED" {
		t.Fatalf("approve: %#v err=%v", approved, err)
	}

	before := f.catalog.stock[f.item.ProductVariantID]
	received, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if received.Status != "COMPLETED" || received.Refund == nil || received.Refund.Amount != 100_000 || received.Refund.Method != "MANUAL" {
		t.Fatalf("received=%#v", received)
	}
	if f.catalog.stock[f.item.ProductVariantID] != before+1 {
		t.Fatalf("resellable stock=%d", f.catalog.stock[f.item.ProductVariantID])
	}
	if f.gateway.refundCalls != 0 {
		t.Fatal("manual payment must not call Midtrans")
	}

	_, err = f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	assertKind(t, err, apperrors.KindConflict)
	if f.catalog.stock[f.item.ProductVariantID] != before+1 {
		t.Fatal("second receive must not restore stock again")
	}

	done, err := f.svc.ManualRefund(context.Background(), f.admin, returnID, dto.ManualRefundRequest{ManualReference: "TRX-1001"})
	if err != nil || done.Refund.Status != "SUCCEEDED" || done.Refund.ManualReference != "TRX-1001" {
		t.Fatalf("manual=%#v err=%v", done, err)
	}
}

func TestReceiveNotResellableDoesNotRestoreStock(t *testing.T) {
	f := newReturnFixture(t, "bank_transfer", 1, 100_000, 0, 0)
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	before := f.catalog.stock[f.item.ProductVariantID]
	if _, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(false)}},
	}); err != nil {
		t.Fatalf("receive: %v", err)
	}
	if f.catalog.stock[f.item.ProductVariantID] != before {
		t.Fatal("unsellable goods must not return to stock")
	}
}

func TestExchangeReceiveMovesReplacementStock(t *testing.T) {
	f := newReturnFixture(t, "gopay", 1, 100_000, 0, 0)
	exchangeID := uuid.New()
	f.catalog.variants[exchangeID] = &catalogcontracts.SellableVariant{
		Variant:      catalogentity.ProductVariant{ID: exchangeID, ProductID: f.item.ProductID, Size: "43", Stock: 2},
		ProductID:    f.item.ProductID,
		UnitPrice:    100_000,
		IsActive:     true,
		IsStorefront: true,
	}
	f.catalog.stock[exchangeID] = 2

	created, err := f.svc.Create(context.Background(), f.owner, f.order.OrderNumber, dto.CreateReturnRequest{
		Type: "EXCHANGE", Reason: "need a larger size please",
		Items: []dto.ReturnItemRequest{{OrderItemID: f.item.ID.String(), Quantity: 1, ExchangeVariantID: exchangeID.String()}},
	})
	if err != nil {
		t.Fatalf("create exchange: %v", err)
	}
	returnID := uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	originalBefore := f.catalog.stock[f.item.ProductVariantID]
	received, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	if err != nil {
		t.Fatalf("receive exchange: %v", err)
	}
	if received.Refund != nil {
		t.Fatal("exchange must not create a refund")
	}
	if f.catalog.stock[exchangeID] != 1 || f.catalog.stock[f.item.ProductVariantID] != originalBefore+1 {
		t.Fatalf("stock original=%d exchange=%d", f.catalog.stock[f.item.ProductVariantID], f.catalog.stock[exchangeID])
	}
}

func TestExchangeReceiveCancelsWhenReplacementStockMissing(t *testing.T) {
	f := newReturnFixture(t, "gopay", 1, 100_000, 0, 0)
	exchangeID := uuid.New()
	f.catalog.variants[exchangeID] = &catalogcontracts.SellableVariant{
		Variant:      catalogentity.ProductVariant{ID: exchangeID, ProductID: f.item.ProductID, Size: "43", Stock: 1},
		ProductID:    f.item.ProductID,
		UnitPrice:    100_000,
		IsActive:     true,
		IsStorefront: true,
	}
	f.catalog.stock[exchangeID] = 1
	created, err := f.svc.Create(context.Background(), f.owner, f.order.OrderNumber, dto.CreateReturnRequest{
		Type: "EXCHANGE", Reason: "need a larger size please",
		Items: []dto.ReturnItemRequest{{OrderItemID: f.item.ID.String(), Quantity: 1, ExchangeVariantID: exchangeID.String()}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	returnID := uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	f.catalog.stock[exchangeID] = 0
	f.catalog.variants[exchangeID].Variant.Stock = 0
	_, err = f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	assertKind(t, err, apperrors.KindConflict)
	stored, _ := f.returns.GetByID(context.Background(), returnID)
	if stored.Status != entity.ReturnApproved {
		t.Fatalf("status=%s", stored.Status)
	}
}

func TestPartialRefundUsesCumulativeDiscountShare(t *testing.T) {
	f := newReturnFixture(t, "bank_transfer", 3, 50_000, 10_000, 12_000)
	first := f.createReturn(t, 1)
	firstID := uuid.MustParse(first.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, firstID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	received, err := f.svc.Receive(context.Background(), f.admin, firstID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(false)}},
	})
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	// Net item value is 150000 - 10000 = 140000. One of three units refunds floor(140000/3)=46666.
	if received.Refund == nil || received.Refund.Amount != 46_666 {
		t.Fatalf("first partial refund=%#v", received.Refund)
	}

	second := f.createReturn(t, 2)
	secondID := uuid.MustParse(second.ID)
	approved, err = f.svc.Decide(context.Background(), f.admin, secondID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve second: %v", err)
	}
	received, err = f.svc.Receive(context.Background(), f.admin, secondID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(false)}},
	})
	if err != nil {
		t.Fatalf("receive second: %v", err)
	}
	if received.Refund == nil || received.Refund.Amount != 140_000-46_666 {
		t.Fatalf("remaining refund=%#v", received.Refund)
	}
}

func TestMidtransRefundSendsAmountAndKeepsUncertainProcessing(t *testing.T) {
	f := newReturnFixture(t, "qris", 1, 100_000, 0, 15_000)
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	received, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if f.gateway.lastAmount != 100_000 {
		t.Fatalf("refund amount=%d, shipping must stay excluded", f.gateway.lastAmount)
	}
	if received.Refund == nil || received.Refund.Status != "SUCCEEDED" {
		t.Fatalf("refund=%#v", received.Refund)
	}

	uncertain := newReturnFixture(t, "qris", 1, 100_000, 0, 15_000)
	uncertain.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptUncertain, FailureReason: "timeout"}
	created = uncertain.createReturn(t, 1)
	returnID = uuid.MustParse(created.ID)
	approved, err = uncertain.svc.Decide(context.Background(), uncertain.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve uncertain: %v", err)
	}
	received, err = uncertain.svc.Receive(context.Background(), uncertain.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	if err != nil {
		t.Fatalf("receive uncertain: %v", err)
	}
	if received.Refund == nil || received.Refund.Status != "PROCESSING" {
		t.Fatalf("uncertain refund=%#v", received.Refund)
	}
	_, err = uncertain.svc.ManualRefund(context.Background(), uncertain.admin, returnID, dto.ManualRefundRequest{})
	assertKind(t, err, apperrors.KindConflict)
}

func TestFailedMidtransRefundCanRetryOrSwitchManual(t *testing.T) {
	f := newReturnFixture(t, "credit_card", 1, 90_000, 0, 0)
	f.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund window closed"}
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	received, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	})
	if err != nil || received.Refund.Status != "FAILED" {
		t.Fatalf("failed refund=%#v err=%v", received, err)
	}

	f.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptSucceeded}
	retried, err := f.svc.RetryRefund(context.Background(), f.admin, returnID)
	if err != nil || retried.Refund.Status != "SUCCEEDED" {
		t.Fatalf("retry=%#v err=%v", retried, err)
	}

	manual := newReturnFixture(t, "credit_card", 1, 90_000, 0, 0)
	manual.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund disabled"}
	created = manual.createReturn(t, 1)
	returnID = uuid.MustParse(created.ID)
	approved, _ = manual.svc.Decide(context.Background(), manual.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if _, err := manual.svc.Receive(context.Background(), manual.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	}); err != nil {
		t.Fatalf("receive manual switch: %v", err)
	}
	switched, err := manual.svc.ManualRefund(context.Background(), manual.admin, returnID, dto.ManualRefundRequest{})
	if err != nil || switched.Refund.Status != "AWAITING_MANUAL" || switched.Refund.Method != "MANUAL" {
		t.Fatalf("switch=%#v err=%v", switched, err)
	}
}

func TestDefiniteRefundRejectionStaysProcessingWhenStatusCheckFails(t *testing.T) {
	f := newReturnFixture(t, "qris", 1, 90_000, 0, 0)
	f.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund key conflict", StatusCode: "412"}
	f.gateway.lookups = []fakeLookup{
		{found: false},
		{err: errors.New("midtrans refund status: unexpected status 401")},
	}
	returnID := receiveApprovedReturn(t, f)
	stored, _ := f.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.Status != entity.RefundProcessing {
		t.Fatalf("refund=%#v", stored)
	}
	if f.gateway.refundCalls != 1 {
		t.Fatalf("refund calls=%d", f.gateway.refundCalls)
	}
	_, err := f.svc.ManualRefund(context.Background(), f.admin, returnID, dto.ManualRefundRequest{})
	assertKind(t, err, apperrors.KindConflict)
}

func TestDefiniteRefundRejectionSucceedsWhenStatusAlreadyHasKey(t *testing.T) {
	f := newReturnFixture(t, "credit_card", 1, 90_000, 0, 0)
	f.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund key conflict", StatusCode: "412"}
	f.gateway.lookups = []fakeLookup{
		{found: false},
		{found: true, amount: 90_000},
	}
	returnID := receiveApprovedReturn(t, f)
	stored, _ := f.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.Status != entity.RefundSucceeded || stored.RefundedAt == nil {
		t.Fatalf("refund=%#v", stored)
	}
	_, err := f.svc.RetryRefund(context.Background(), f.admin, returnID)
	assertKind(t, err, apperrors.KindConflict)
}

func TestFailedStatusLookupDoesNotCallRefundAPI(t *testing.T) {
	f := newReturnFixture(t, "qris", 1, 100_000, 0, 15_000)
	f.gateway.lookupErr = errors.New("midtrans refund status: unexpected status 404")
	returnID := receiveApprovedReturn(t, f)
	stored, _ := f.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.Status != entity.RefundProcessing {
		t.Fatalf("refund=%#v", stored)
	}
	if f.gateway.refundCalls != 0 {
		t.Fatalf("refund calls=%d", f.gateway.refundCalls)
	}
	if err := f.svc.ReconcileProcessingRefunds(context.Background()); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if f.gateway.refundCalls != 0 {
		t.Fatalf("reconcile called refund API %d times", f.gateway.refundCalls)
	}
	stored, _ = f.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.Status != entity.RefundProcessing {
		t.Fatalf("after reconcile refund=%#v", stored)
	}
}

func TestRetryAfterKeyExpiryRequiresOldKeyToBeAbsent(t *testing.T) {
	found := newReturnFixture(t, "credit_card", 1, 90_000, 0, 0)
	found.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund window closed"}
	returnID := receiveApprovedReturn(t, found)
	refund, _ := found.returns.GetRefundByReturnID(context.Background(), returnID)
	if refund.Status != entity.RefundFailed {
		t.Fatalf("failed refund=%#v", refund)
	}
	expired := found.svc.now().Add(-entity.RefundKeyReuseWindow - time.Hour)
	refund.RefundKeyIssuedAt = &expired
	if err := found.returns.SaveRefund(context.Background(), refund); err != nil {
		t.Fatalf("age key: %v", err)
	}
	oldKey := refund.RefundKey
	found.gateway.lookupFound = true
	found.gateway.lookupAmount = 90_000
	retried, err := found.svc.RetryRefund(context.Background(), found.admin, returnID)
	if err != nil || retried.Refund.Status != "SUCCEEDED" {
		t.Fatalf("retry=%#v err=%v", retried, err)
	}
	stored, _ := found.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.RefundKey != oldKey || found.gateway.refundCalls != 1 {
		t.Fatalf("key=%s calls=%d", stored.RefundKey, found.gateway.refundCalls)
	}

	blocked := newReturnFixture(t, "credit_card", 1, 90_000, 0, 0)
	blocked.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund window closed"}
	returnID = receiveApprovedReturn(t, blocked)
	refund, _ = blocked.returns.GetRefundByReturnID(context.Background(), returnID)
	expired = blocked.svc.now().Add(-entity.RefundKeyReuseWindow - time.Hour)
	refund.RefundKeyIssuedAt = &expired
	if err := blocked.returns.SaveRefund(context.Background(), refund); err != nil {
		t.Fatalf("age blocked key: %v", err)
	}
	oldKey = refund.RefundKey
	blocked.gateway.lookupErr = errors.New("midtrans refund status: unexpected status 401")
	_, err = blocked.svc.RetryRefund(context.Background(), blocked.admin, returnID)
	assertKind(t, err, apperrors.KindInternal)
	stored, _ = blocked.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.Status != entity.RefundFailed || stored.RefundKey != oldKey || blocked.gateway.refundCalls != 1 {
		t.Fatalf("blocked refund=%#v calls=%d", stored, blocked.gateway.refundCalls)
	}
	_, err = blocked.svc.ManualRefund(context.Background(), blocked.admin, returnID, dto.ManualRefundRequest{})
	assertKind(t, err, apperrors.KindInternal)

	rotated := newReturnFixture(t, "credit_card", 1, 90_000, 0, 0)
	rotated.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "refund window closed"}
	returnID = receiveApprovedReturn(t, rotated)
	refund, _ = rotated.returns.GetRefundByReturnID(context.Background(), returnID)
	expired = rotated.svc.now().Add(-entity.RefundKeyReuseWindow - time.Hour)
	refund.RefundKeyIssuedAt = &expired
	if err := rotated.returns.SaveRefund(context.Background(), refund); err != nil {
		t.Fatalf("age rotated key: %v", err)
	}
	oldKey = refund.RefundKey
	rotated.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptSucceeded}
	retried, err = rotated.svc.RetryRefund(context.Background(), rotated.admin, returnID)
	if err != nil || retried.Refund.Status != "SUCCEEDED" {
		t.Fatalf("rotated retry=%#v err=%v", retried, err)
	}
	stored, _ = rotated.returns.GetRefundByReturnID(context.Background(), returnID)
	if stored.RefundKey == oldKey || rotated.gateway.refundCalls != 2 {
		t.Fatalf("rotated key=%s old=%s calls=%d", stored.RefundKey, oldKey, rotated.gateway.refundCalls)
	}
}

func TestRefundWebhookConfirmsProcessingRefundWithoutChangingOrder(t *testing.T) {
	f := newReturnFixture(t, "qris", 1, 100_000, 0, 15_000)
	f.gateway.attempt = midtrans.RefundAttempt{Kind: midtrans.RefundAttemptUncertain}
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)
	approved, _ := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if _, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	}); err != nil {
		t.Fatalf("receive: %v", err)
	}
	f.gateway.lookupFound = true
	f.gateway.lookupAmount = 100_000
	if err := f.svc.HandleRefundNotification(context.Background(), f.order.OrderNumber, "115000"); err != nil {
		t.Fatalf("webhook: %v", err)
	}
	stored, _ := f.returns.GetByID(context.Background(), returnID)
	if stored.Refund == nil || stored.Refund.Status != entity.RefundSucceeded {
		t.Fatalf("refund=%#v", stored.Refund)
	}
	order, _ := f.orders.GetByOrderNumber(context.Background(), f.order.OrderNumber)
	if order.Status != entity.StatusDelivered {
		t.Fatalf("order status changed to %s", order.Status)
	}
}

func TestReportIncludesSucceededRefunds(t *testing.T) {
	f := newReturnFixture(t, "bank_transfer", 1, 100_000, 0, 0)
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)
	approved, _ := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if _, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	}); err != nil {
		t.Fatalf("receive: %v", err)
	}
	if _, err := f.svc.ManualRefund(context.Background(), f.admin, returnID, dto.ManualRefundRequest{ManualReference: "TRX-9"}); err != nil {
		t.Fatalf("manual: %v", err)
	}
	refund, _ := f.returns.GetRefundByReturnID(context.Background(), returnID)
	paidAt := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	order, _ := f.orders.GetByOrderNumber(context.Background(), f.order.OrderNumber)
	order.PaidAt = &paidAt
	f.orders.orders[order.ID] = order

	svc := NewOrderService(f.orders, stubAddressReader{}, stubUserReader{}, f.catalog, f.catalog, stubInventory{}, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	svc.SetReturns(f.returns)
	// Manual completion uses service clock, which is 2026-12-21.
	report, err := svc.Report(context.Background(), dto.AdminReportQuery{StartDate: "2026-12-21", EndDate: "2026-12-21"})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if report.RefundAmount != 100_000 || report.NetRevenue != report.Revenue-100_000 {
		t.Fatalf("refund=%d net=%d revenue=%d refunded_at=%v", report.RefundAmount, report.NetRevenue, report.Revenue, refund.RefundedAt)
	}
}

func TestCancelStillOnlyAllowsPending(t *testing.T) {
	f := newReturnFixture(t, "qris", 1, 100_000, 0, 0)
	svc := NewOrderService(f.orders, stubAddressReader{}, stubUserReader{}, f.catalog, f.catalog, nil, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	_, err := svc.Cancel(context.Background(), f.owner, f.order.OrderNumber)
	assertKind(t, err, apperrors.KindConflict)
}

func assertKind(t *testing.T, err error, kind apperrors.Kind) {
	t.Helper()
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != kind {
		t.Fatalf("expected %s, got %v", kind, err)
	}
}

func boolPtr(v bool) *bool { return &v }

func receiveApprovedReturn(t *testing.T, f *returnFixture) uuid.UUID {
	t.Helper()
	created := f.createReturn(t, 1)
	returnID := uuid.MustParse(created.ID)
	approved, err := f.svc.Decide(context.Background(), f.admin, returnID, dto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := f.svc.Receive(context.Background(), f.admin, returnID, dto.ReceiveReturnRequest{
		Items: []dto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: boolPtr(true)}},
	}); err != nil {
		t.Fatalf("receive: %v", err)
	}
	return returnID
}
