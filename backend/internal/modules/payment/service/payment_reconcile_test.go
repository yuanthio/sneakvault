package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
)

type reconcileGateway struct {
	status     *midtrans.TransactionStatus
	snapStatus *midtrans.TransactionStatus
	checkErr   error
	snapErr    error
	expireErr  error
	expireCall int
	checks     int
	snapChecks int
}

func (g *reconcileGateway) CreateSnapTransaction(context.Context, midtrans.SnapRequest) (*midtrans.SnapResult, error) {
	return nil, errors.New("not used")
}

func (g *reconcileGateway) ExpireTransaction(context.Context, midtrans.SnapRequest) error {
	g.expireCall++
	if g.expireErr != nil {
		return g.expireErr
	}
	if g.status != nil {
		g.status.TransactionStatus = "expire"
	}
	return nil
}

func (g *reconcileGateway) CheckTransaction(_ context.Context, orderID string) (*midtrans.TransactionStatus, error) {
	g.checks++
	if g.checkErr != nil {
		return nil, g.checkErr
	}
	if g.status == nil {
		return &midtrans.TransactionStatus{Found: false, OrderID: orderID}, nil
	}
	clone := *g.status
	if clone.OrderID == "" {
		clone.OrderID = orderID
	}
	return &clone, nil
}

func (g *reconcileGateway) CheckSnapTransaction(_ context.Context, _, orderID string) (*midtrans.TransactionStatus, error) {
	g.snapChecks++
	if g.snapErr != nil {
		return nil, g.snapErr
	}
	if g.snapStatus == nil {
		return &midtrans.TransactionStatus{Found: false, OrderID: orderID}, nil
	}
	clone := *g.snapStatus
	if clone.OrderID == "" {
		clone.OrderID = orderID
	}
	return &clone, nil
}

func newReconcileService(gateway *reconcileGateway, orders *memoryOrders, stock *memoryStock) *PaymentService {
	return NewPaymentService(gateway, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())
}

func TestReconcilePendingOrderMarksSettlementPaid(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(200_000)
	stock := &memoryStock{}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "settlement", PaymentType: "qris", GrossAmount: "200000.00",
	}}
	svc := newReconcileService(gateway, orders, stock)
	notifier := &recordingNotifier{}
	svc.SetNotifier(notifier)

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	order := orders.byNumber[orderNumber]
	if order.Status != entity.StatusPaid || order.PaymentType != "qris" || order.PaidAt == nil {
		t.Fatalf("unexpected order: %+v", order)
	}
	if len(stock.released) != 0 {
		t.Fatalf("paid reconciliation must not release stock: %+v", stock.released)
	}
	if len(notifier.changes) != 1 || notifier.changes[0].Status != string(entity.StatusPaid) {
		t.Fatalf("expected paid notification, got %+v", notifier.changes)
	}
}

func TestReconcilePendingOrderLeavesOpenPaymentPending(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(150_000)
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "pending", GrossAmount: "150000.00",
		ExpiryTime: time.Now().UTC().Add(10 * time.Minute), HasExpiry: true,
	}}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if gateway.expireCall != 0 {
		t.Fatalf("open payment must not be expired")
	}
}

func TestReconcilePendingOrderReturnsMidtransFailure(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(150_000)
	svc := newReconcileService(&reconcileGateway{checkErr: errors.New("midtrans unavailable")}, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err == nil {
		t.Fatal("expected midtrans failure")
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
}

func TestReconcilePendingOrderIsIdempotent(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	stock := &memoryStock{}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "expire", GrossAmount: "120000.00",
	}}
	svc := newReconcileService(gateway, orders, stock)

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("first reconcile: %v", err)
	}
	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("second reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusExpired {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 2 {
		t.Fatalf("stock released=%d want 2", stock.released[variantID])
	}
	if gateway.checks != 1 {
		t.Fatalf("second reconcile must skip a non-pending order, checks=%d", gateway.checks)
	}
}

func TestReconcilePendingOrderIgnoresLateSettlement(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	orders.byNumber[orderNumber].Status = entity.StatusCancelled
	stock := &memoryStock{}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "settlement", GrossAmount: "120000.00",
	}}
	svc := newReconcileService(gateway, orders, stock)

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusCancelled {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 0 {
		t.Fatalf("late settlement must not touch released stock")
	}
	if gateway.checks != 0 {
		t.Fatalf("cancelled order must not be checked, checks=%d", gateway.checks)
	}
}

func TestReconcilePendingOrderExpiresOverdueCharge(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	stock := &memoryStock{}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "pending", GrossAmount: "120000.00",
		ExpiryTime: time.Now().UTC().Add(-time.Minute), HasExpiry: true,
	}}
	svc := newReconcileService(gateway, orders, stock)

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusExpired {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 2 || gateway.expireCall != 1 {
		t.Fatalf("released=%d expireCalls=%d", stock.released[variantID], gateway.expireCall)
	}
}

func TestReconcilePendingOrderKeepsFreshMissingCharge(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	gateway := &reconcileGateway{}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending || gateway.expireCall != 0 {
		t.Fatalf("fresh snap checkout must stay pending")
	}
	if gateway.snapChecks != 1 {
		t.Fatalf("missing Core charge must fall back to Snap status, snapChecks=%d", gateway.snapChecks)
	}
}

func TestReconcilePendingOrderUsesSnapSettlementWhenCoreMissing(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(1_399_000)
	gateway := &reconcileGateway{
		snapStatus: &midtrans.TransactionStatus{
			Found: true, TransactionStatus: "settlement", FraudStatus: "accept",
			PaymentType: "bank_transfer", GrossAmount: "1399000.00",
		},
	}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	order := orders.byNumber[orderNumber]
	if order.Status != entity.StatusPaid || order.PaymentType != "bank_transfer" || order.PaidAt == nil {
		t.Fatalf("unexpected order: %+v", order)
	}
	if gateway.checks != 1 || gateway.snapChecks != 1 {
		t.Fatalf("checks=%d snapChecks=%d", gateway.checks, gateway.snapChecks)
	}
}

func TestReconcilePendingOrdersContinuesAfterOneFailure(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	gateway := &reconcileGateway{checkErr: errors.New("midtrans unavailable")}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrders(context.Background()); err != nil {
		t.Fatalf("batch reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("failed check must leave the order pending")
	}
}

func TestReconcilePendingOrderRejectsGrossMismatchSettlement(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "settlement", GrossAmount: "1.00",
	}}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("mismatched settlement must stay pending, status=%s", orders.byNumber[orderNumber].Status)
	}
	if gateway.expireCall != 0 {
		t.Fatal("paid mismatch must not expire the Midtrans transaction")
	}
}

func TestReconcilePendingOrderRejectsEmptyGrossSettlement(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "settlement",
	}}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("empty gross amount must not mark paid, status=%s", orders.byNumber[orderNumber].Status)
	}
}

func TestReconcilePendingOrderExpiresOverdueGrossMismatch(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	stock := &memoryStock{}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "pending", GrossAmount: "1.00",
		ExpiryTime: time.Now().UTC().Add(-time.Minute), HasExpiry: true,
	}}
	svc := newReconcileService(gateway, orders, stock)

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusExpired {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 2 || gateway.expireCall != 1 {
		t.Fatalf("released=%d expireCalls=%d", stock.released[variantID], gateway.expireCall)
	}
}

func TestReconcilePendingOrderMarksFailureFailed(t *testing.T) {
	t.Parallel()

	orders, variantID, orderNumber := seedPendingOrder(120_000)
	stock := &memoryStock{}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "failure", GrossAmount: "120000.00",
	}}
	svc := newReconcileService(gateway, orders, stock)

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusFailed {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 2 {
		t.Fatalf("released=%d", stock.released[variantID])
	}
}

func TestReconcilePendingOrderRejectsOrderIDMismatch(t *testing.T) {
	t.Parallel()

	orders, _, orderNumber := seedPendingOrder(120_000)
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, OrderID: "SV-OTHER", TransactionStatus: "settlement", GrossAmount: "120000.00",
	}}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrder(context.Background(), orderNumber); err == nil {
		t.Fatal("expected order id mismatch")
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
}

func TestReconcilePendingOrdersRotatesPastFirstBatch(t *testing.T) {
	t.Parallel()

	orders := &memoryOrders{byNumber: map[string]*entity.Order{}}
	base := time.Now().UTC().Add(-time.Hour)
	for i := 0; i < pendingReconcileBatch+1; i++ {
		orderNumber := fmt.Sprintf("SV-BATCH-%02d", i)
		orders.byNumber[orderNumber] = &entity.Order{
			OrderNumber: orderNumber,
			TotalAmount: 120_000,
			Status:      entity.StatusPending,
			CreatedAt:   base.Add(time.Duration(i) * time.Second),
		}
	}
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "pending", GrossAmount: "120000.00",
		ExpiryTime: time.Now().UTC().Add(time.Hour), HasExpiry: true,
	}}
	svc := newReconcileService(gateway, orders, &memoryStock{})

	if err := svc.ReconcilePendingOrders(context.Background()); err != nil {
		t.Fatalf("first batch: %v", err)
	}
	if gateway.checks != pendingReconcileBatch {
		t.Fatalf("first batch checks=%d", gateway.checks)
	}
	if err := svc.ReconcilePendingOrders(context.Background()); err != nil {
		t.Fatalf("second batch: %v", err)
	}
	if gateway.checks != pendingReconcileBatch+1 {
		t.Fatalf("second batch must reach the leftover order, checks=%d", gateway.checks)
	}
}

func TestReconcilePendingOrdersSkipsWhenLockHeld(t *testing.T) {
	t.Parallel()

	orders, _, _ := seedPendingOrder(120_000)
	gateway := &reconcileGateway{status: &midtrans.TransactionStatus{
		Found: true, TransactionStatus: "pending", GrossAmount: "120000.00",
	}}
	svc := newReconcileService(gateway, orders, &memoryStock{})
	svc.SetLocker(heldReconcileLocker{})

	if err := svc.ReconcilePendingOrders(context.Background()); err != nil {
		t.Fatalf("batch reconcile: %v", err)
	}
	if gateway.checks != 0 {
		t.Fatalf("held lock must skip Midtrans checks, checks=%d", gateway.checks)
	}
}

type heldReconcileLocker struct{}

func (heldReconcileLocker) TryLock(context.Context, string, time.Duration) (string, bool, error) {
	return "", false, nil
}

func (heldReconcileLocker) Unlock(context.Context, string, string) error {
	return nil
}
