package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type fakeGateway struct {
	result    *midtrans.SnapResult
	err       error
	expireErr error
}

func (f *fakeGateway) CreateSnapTransaction(_ context.Context, _ midtrans.SnapRequest) (*midtrans.SnapResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func (f *fakeGateway) ExpireTransaction(_ context.Context, _ midtrans.SnapRequest) error {
	return f.expireErr
}

func (f *fakeGateway) CheckTransaction(_ context.Context, _ string) (*midtrans.TransactionStatus, error) {
	return &midtrans.TransactionStatus{Found: false}, nil
}

func (f *fakeGateway) CheckSnapTransaction(_ context.Context, _, orderID string) (*midtrans.TransactionStatus, error) {
	return &midtrans.TransactionStatus{Found: false, OrderID: orderID}, nil
}

type fakeVerifier struct {
	ok bool
}

func (f fakeVerifier) VerifySignature(_, _, _, _ string) bool {
	return f.ok
}

type memoryOrders struct {
	byNumber map[string]*entity.Order
}

func (m *memoryOrders) Create(_ context.Context, order *entity.Order) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	clone := *order
	clone.Items = append([]entity.OrderItem(nil), order.Items...)
	m.byNumber[order.OrderNumber] = &clone
	return nil
}
func (m *memoryOrders) UpdateSnapDetails(context.Context, uuid.UUID, string, string) error {
	return nil
}
func (m *memoryOrders) UpdateStatus(_ context.Context, orderID uuid.UUID, status entity.Status) error {
	for _, order := range m.byNumber {
		if order.ID == orderID {
			order.Status = status
			return nil
		}
	}
	return apperrors.NotFound("order not found")
}
func (m *memoryOrders) UpdatePaymentOutcome(_ context.Context, orderID uuid.UUID, status entity.Status, paymentType string, paidAt *time.Time) error {
	for _, order := range m.byNumber {
		if order.ID == orderID {
			order.Status = status
			order.PaymentType = paymentType
			order.PaidAt = paidAt
			return nil
		}
	}
	return apperrors.NotFound("order not found")
}
func (m *memoryOrders) UpdateFulfillment(_ context.Context, orderID uuid.UUID, status entity.Status, trackingNumber string, shippedAt, deliveredAt *time.Time) error {
	for _, order := range m.byNumber {
		if order.ID == orderID {
			order.Status = status
			order.TrackingNumber = trackingNumber
			if shippedAt != nil {
				order.ShippedAt = shippedAt
			}
			return nil
		}
	}
	return apperrors.NotFound("order not found")
}
func (m *memoryOrders) GetByID(context.Context, uuid.UUID) (*entity.Order, error) {
	return nil, apperrors.NotFound("order not found")
}
func (m *memoryOrders) GetByOrderNumber(_ context.Context, orderNumber string) (*entity.Order, error) {
	order, ok := m.byNumber[orderNumber]
	if !ok {
		return nil, apperrors.NotFound("order not found")
	}
	clone := *order
	clone.Items = append([]entity.OrderItem(nil), order.Items...)
	return &clone, nil
}
func (m *memoryOrders) GetByOrderNumberForUpdate(ctx context.Context, orderNumber string) (*entity.Order, error) {
	return m.GetByOrderNumber(ctx, orderNumber)
}
func (m *memoryOrders) ListRecentNotifiable(context.Context, uuid.UUID, int) ([]entity.Order, error) {
	return nil, nil
}
func (m *memoryOrders) ListPendingOrders(_ context.Context, cursor orderrepo.PendingReconcileCursor, limit int) ([]orderrepo.PendingOrder, error) {
	pending := make([]orderrepo.PendingOrder, 0)
	for _, order := range m.byNumber {
		if order.Status != entity.StatusPending {
			continue
		}
		if cursor.Set {
			if order.CreatedAt.Before(cursor.CreatedAt) {
				continue
			}
			if order.CreatedAt.Equal(cursor.CreatedAt) && order.OrderNumber <= cursor.OrderNumber {
				continue
			}
		}
		pending = append(pending, orderrepo.PendingOrder{OrderNumber: order.OrderNumber, CreatedAt: order.CreatedAt})
	}
	sort.Slice(pending, func(i, j int) bool {
		if pending[i].CreatedAt.Equal(pending[j].CreatedAt) {
			return pending[i].OrderNumber < pending[j].OrderNumber
		}
		return pending[i].CreatedAt.Before(pending[j].CreatedAt)
	})
	if limit > 0 && len(pending) > limit {
		return pending[:limit], nil
	}
	return pending, nil
}

func (m *memoryOrders) ListByUserID(context.Context, uuid.UUID, int, int) ([]entity.Order, int64, error) {
	return nil, 0, nil
}
func (m *memoryOrders) ListAll(context.Context, orderrepo.AdminOrderFilter, int, int) ([]entity.Order, int64, error) {
	return nil, 0, nil
}
func (m *memoryOrders) CountByStatus(context.Context) (map[entity.Status]int64, error) {
	return map[entity.Status]int64{}, nil
}
func (m *memoryOrders) ReportSales(context.Context, time.Time, time.Time, []string, int) (*orderrepo.SalesReport, error) {
	return &orderrepo.SalesReport{
		TopProducts:  []orderrepo.ProductSale{},
		SoldOutSizes: []orderrepo.SoldOutSize{},
	}, nil
}

type memoryStock struct {
	released map[uuid.UUID]int
}

func (m *memoryStock) ReserveStock(context.Context, uuid.UUID, int) error { return nil }
func (m *memoryStock) ReleaseStock(_ context.Context, variantID uuid.UUID, quantity int) error {
	if m.released == nil {
		m.released = make(map[uuid.UUID]int)
	}
	m.released[variantID] += quantity
	return nil
}

type passthroughTX struct{}

func (passthroughTX) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func seedPendingOrder(total int64) (*memoryOrders, uuid.UUID, string) {
	variantID := uuid.New()
	orderNumber := "SV-TEST-001"
	orderID := uuid.New()
	repo := &memoryOrders{byNumber: map[string]*entity.Order{
		orderNumber: {
			ID:          orderID,
			OrderNumber: orderNumber,
			UserID:      uuid.New(),
			TotalAmount: total,
			Status:      entity.StatusPending,
			SnapToken:   "snap-token",
			CreatedAt:   time.Now().UTC(),
			Items: []entity.OrderItem{{
				ID:               uuid.New(),
				OrderID:          orderID,
				ProductVariantID: variantID,
				Quantity:         2,
				UnitPrice:        total / 2,
				Subtotal:         total,
			}},
		},
	}}
	return repo, variantID, orderNumber
}

func TestPaymentServiceCreateSnapTransaction(t *testing.T) {
	t.Parallel()

	svc := NewPaymentService(
		&fakeGateway{result: &midtrans.SnapResult{Token: "tok", RedirectURL: "https://pay.test"}},
		fakeVerifier{ok: true},
		&memoryOrders{byNumber: map[string]*entity.Order{}},
		&memoryStock{},
		passthroughTX{},
		zerolog.Nop(),
	)
	got, err := svc.CreateSnapTransaction(context.Background(), midtrans.SnapRequest{
		OrderID: "SV-1", GrossAmount: 150000,
	})
	if err != nil || got.Token != "tok" {
		t.Fatalf("unexpected %#v err=%v", got, err)
	}
}

func TestPaymentServiceExpireTransactionMapsAlreadyPaid(t *testing.T) {
	t.Parallel()

	svc := NewPaymentService(
		&fakeGateway{expireErr: midtrans.ErrTransactionAlreadyPaid},
		fakeVerifier{ok: true},
		&memoryOrders{byNumber: map[string]*entity.Order{}},
		&memoryStock{},
		passthroughTX{},
		zerolog.Nop(),
	)
	err := svc.ExpireTransaction(context.Background(), midtrans.SnapRequest{OrderID: "SV-1", GrossAmount: 150000})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict, got %#v", err)
	}
}

func TestPaymentServiceExpireTransactionMapsGatewayError(t *testing.T) {
	t.Parallel()

	svc := NewPaymentService(
		&fakeGateway{expireErr: errors.New("midtrans down")},
		fakeVerifier{ok: true},
		&memoryOrders{byNumber: map[string]*entity.Order{}},
		&memoryStock{},
		passthroughTX{},
		zerolog.Nop(),
	)
	err := svc.ExpireTransaction(context.Background(), midtrans.SnapRequest{OrderID: "SV-1", GrossAmount: 150000})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindInternal {
		t.Fatalf("expected internal error, got %#v", err)
	}
}

func TestHandleMidtransNotificationRejectsBadSignature(t *testing.T) {
	t.Parallel()
	orders, _, orderNumber := seedPendingOrder(200_000)
	svc := NewPaymentService(nil, fakeVerifier{ok: false}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "200000.00",
		SignatureKey: "bad", TransactionStatus: "settlement",
	})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindUnauthorized {
		t.Fatalf("expected unauthorized, got %#v", err)
	}
}

func TestHandleMidtransNotificationMarksPaidIdempotently(t *testing.T) {
	t.Parallel()
	orders, variantID, orderNumber := seedPendingOrder(200_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())

	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "200000.00",
		SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("first settlement: %v", err)
	}
	order := orders.byNumber[orderNumber]
	if order.Status != entity.StatusPaid || order.PaymentType != "qris" || order.PaidAt == nil {
		t.Fatalf("expected paid order, got %#v", order)
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("duplicate settlement: %v", err)
	}
	if stock.released[variantID] != 0 {
		t.Fatalf("paid path must not release stock, got %d", stock.released[variantID])
	}
}

func TestHandleMidtransNotificationExpireReleasesStockOnce(t *testing.T) {
	t.Parallel()
	orders, variantID, orderNumber := seedPendingOrder(150_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())

	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "202", GrossAmount: "150000",
		SignatureKey: "ok", TransactionStatus: "expire",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("expire: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusExpired {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 2 {
		t.Fatalf("released=%d want 2", stock.released[variantID])
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("duplicate expire: %v", err)
	}
	if stock.released[variantID] != 2 {
		t.Fatalf("duplicate release detected: %d", stock.released[variantID])
	}
}

func TestHandleMidtransNotificationCancelAndDenyReleaseStock(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		status string
		want   entity.Status
	}{
		{status: "cancel", want: entity.StatusCancelled},
		{status: "deny", want: entity.StatusFailed},
	} {
		tc := tc
		t.Run(tc.status, func(t *testing.T) {
			t.Parallel()
			orders, variantID, orderNumber := seedPendingOrder(120_000)
			stock := &memoryStock{}
			svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())
			err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
				OrderID: orderNumber, StatusCode: "202", GrossAmount: "120000",
				SignatureKey: "ok", TransactionStatus: tc.status,
			})
			if err != nil {
				t.Fatalf("%s: %v", tc.status, err)
			}
			if orders.byNumber[orderNumber].Status != tc.want {
				t.Fatalf("status=%s want=%s", orders.byNumber[orderNumber].Status, tc.want)
			}
			if stock.released[variantID] != 2 {
				t.Fatalf("released=%d", stock.released[variantID])
			}
		})
	}
}

func TestHandleMidtransNotificationRejectsGrossMismatch(t *testing.T) {
	t.Parallel()
	orders, _, orderNumber := seedPendingOrder(200_000)
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "1.00",
		SignatureKey: "ok", TransactionStatus: "settlement",
	})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation, got %#v", err)
	}
}

func TestHandleMidtransNotificationCaptureAndChallenge(t *testing.T) {
	t.Parallel()

	t.Run("capture_accept_marks_paid", func(t *testing.T) {
		t.Parallel()
		orders, _, orderNumber := seedPendingOrder(88_000)
		svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
		err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
			OrderID: orderNumber, StatusCode: "200", GrossAmount: "88000",
			SignatureKey: "ok", TransactionStatus: "capture", FraudStatus: "accept", PaymentType: "credit_card",
		})
		if err != nil {
			t.Fatalf("capture: %v", err)
		}
		if orders.byNumber[orderNumber].Status != entity.StatusPaid {
			t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
		}
	})

	t.Run("capture_challenge_ignored", func(t *testing.T) {
		t.Parallel()
		orders, _, orderNumber := seedPendingOrder(88_000)
		svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
		err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
			OrderID: orderNumber, StatusCode: "201", GrossAmount: "88000",
			SignatureKey: "ok", TransactionStatus: "capture", FraudStatus: "challenge",
		})
		if err != nil {
			t.Fatalf("challenge: %v", err)
		}
		if orders.byNumber[orderNumber].Status != entity.StatusPending {
			t.Fatalf("status=%s want PENDING", orders.byNumber[orderNumber].Status)
		}
	})
}

func TestHandleMidtransNotificationIgnoresExpireAfterPaid(t *testing.T) {
	t.Parallel()
	orders, variantID, orderNumber := seedPendingOrder(200_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())

	if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "200000",
		SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
	}); err != nil {
		t.Fatalf("settlement: %v", err)
	}
	if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "202", GrossAmount: "200000",
		SignatureKey: "ok", TransactionStatus: "expire",
	}); err != nil {
		t.Fatalf("expire after paid: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPaid {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 0 {
		t.Fatalf("must not release stock after paid, got %d", stock.released[variantID])
	}
}

func TestHandleMidtransNotificationDuplicateCancelIdempotent(t *testing.T) {
	t.Parallel()
	orders, variantID, orderNumber := seedPendingOrder(99_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())
	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "202", GrossAmount: "99000",
		SignatureKey: "ok", TransactionStatus: "cancel",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("duplicate cancel: %v", err)
	}
	if stock.released[variantID] != 2 {
		t.Fatalf("released=%d want 2", stock.released[variantID])
	}
	if orders.byNumber[orderNumber].Status != entity.StatusCancelled {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
}

func TestHandleMidtransNotificationIgnoresSettlementAfterStockReleased(t *testing.T) {
	t.Parallel()

	for _, status := range []entity.Status{entity.StatusCancelled, entity.StatusExpired, entity.StatusFailed} {
		status := status
		t.Run(string(status), func(t *testing.T) {
			t.Parallel()
			orders, variantID, orderNumber := seedPendingOrder(200_000)
			orders.byNumber[orderNumber].Status = status
			stock := &memoryStock{}
			svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())

			if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
				OrderID: orderNumber, StatusCode: "200", GrossAmount: "200000",
				SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
			}); err != nil {
				t.Fatalf("late settlement on %s: %v", status, err)
			}
			if orders.byNumber[orderNumber].Status != status {
				t.Fatalf("status=%s want=%s", orders.byNumber[orderNumber].Status, status)
			}
			if orders.byNumber[orderNumber].PaidAt != nil {
				t.Fatal("late settlement must not set paid_at after stock was released")
			}
			if stock.released[variantID] != 0 {
				t.Fatalf("late settlement must not touch stock, got %d", stock.released[variantID])
			}
		})
	}
}

func TestHandleMidtransNotificationDoesNotOverwriteFulfillment(t *testing.T) {
	t.Parallel()

	for _, status := range []entity.Status{entity.StatusProcessing, entity.StatusShipped, entity.StatusDelivered} {
		status := status
		t.Run(string(status), func(t *testing.T) {
			t.Parallel()
			orders, variantID, orderNumber := seedPendingOrder(200_000)
			orders.byNumber[orderNumber].Status = status
			stock := &memoryStock{}
			svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())

			for _, transactionStatus := range []string{"expire", "cancel", "deny", "settlement"} {
				if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
					OrderID: orderNumber, StatusCode: "200", GrossAmount: "200000",
					SignatureKey: "ok", TransactionStatus: transactionStatus,
				}); err != nil {
					t.Fatalf("%s webhook on %s: %v", transactionStatus, status, err)
				}
			}
			if orders.byNumber[orderNumber].Status != status {
				t.Fatalf("status=%s want=%s", orders.byNumber[orderNumber].Status, status)
			}
			if stock.released[variantID] != 0 {
				t.Fatalf("fulfillment must not release stock, got %d", stock.released[variantID])
			}
		})
	}
}

func TestHandleMidtransNotificationFailureMarksFailed(t *testing.T) {
	t.Parallel()
	orders, variantID, orderNumber := seedPendingOrder(150_000)
	stock := &memoryStock{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, stock, passthroughTX{}, zerolog.Nop())

	if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "202", GrossAmount: "150000",
		SignatureKey: "ok", TransactionStatus: "failure",
	}); err != nil {
		t.Fatalf("failure: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusFailed {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
	if stock.released[variantID] != 2 {
		t.Fatalf("released=%d", stock.released[variantID])
	}
}

func TestHandleMidtransNotificationPendingStatusIgnored(t *testing.T) {
	t.Parallel()
	orders, _, orderNumber := seedPendingOrder(50_000)
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "201", GrossAmount: "50000",
		SignatureKey: "ok", TransactionStatus: "pending",
	}); err != nil {
		t.Fatalf("pending: %v", err)
	}
	if orders.byNumber[orderNumber].Status != entity.StatusPending {
		t.Fatalf("status=%s", orders.byNumber[orderNumber].Status)
	}
}

func TestGrossAmountMatches(t *testing.T) {
	t.Parallel()
	if !grossAmountMatches("150000.00", 150000) || !grossAmountMatches("150000", 150000) {
		t.Fatal("expected match")
	}
	if grossAmountMatches("149999.00", 150000) {
		t.Fatal("expected mismatch")
	}
}

type memoryCouponRestorer struct {
	restored []uuid.UUID
}

func (m *memoryCouponRestorer) RestoreOrder(_ context.Context, orderID uuid.UUID) error {
	m.restored = append(m.restored, orderID)
	return nil
}

func TestHandleMidtransNotificationExpireRestoresCouponOnce(t *testing.T) {
	t.Parallel()
	orders, _, orderNumber := seedPendingOrder(150_000)
	restorer := &memoryCouponRestorer{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	svc.SetCoupons(restorer)

	note := paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "202", GrossAmount: "150000",
		SignatureKey: "ok", TransactionStatus: "expire",
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("expire: %v", err)
	}
	if len(restorer.restored) != 1 {
		t.Fatalf("restored=%v", restorer.restored)
	}
	if err := svc.HandleMidtransNotification(context.Background(), note); err != nil {
		t.Fatalf("duplicate expire: %v", err)
	}
	if len(restorer.restored) != 1 {
		t.Fatalf("duplicate restore detected: %v", restorer.restored)
	}
}

func TestHandleMidtransNotificationPaidDoesNotRestoreCoupon(t *testing.T) {
	t.Parallel()
	orders, _, orderNumber := seedPendingOrder(200_000)
	restorer := &memoryCouponRestorer{}
	svc := NewPaymentService(nil, fakeVerifier{ok: true}, orders, &memoryStock{}, passthroughTX{}, zerolog.Nop())
	svc.SetCoupons(restorer)

	if err := svc.HandleMidtransNotification(context.Background(), paymentdto.MidtransNotification{
		OrderID: orderNumber, StatusCode: "200", GrossAmount: "200000.00",
		SignatureKey: "ok", TransactionStatus: "settlement", PaymentType: "qris",
	}); err != nil {
		t.Fatalf("settlement: %v", err)
	}
	if len(restorer.restored) != 0 {
		t.Fatalf("paid order must keep coupon usage, restored=%v", restorer.restored)
	}
}

var _ catalogcontracts.StockReserver = (*memoryStock)(nil)
