package integration_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	orderdto "github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	orderservice "github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func TestConcurrentReturnsCannotExceedPurchasedQuantity(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	fixture := seedDeliveredReturnFixture(t, store, 2)
	svc := newIntegrationReturnService(store)

	const workers = 8
	var success atomic.Int64
	var conflicts atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_, err := svc.Create(ctx, fixture.userID, fixture.orderNumber, orderdto.CreateReturnRequest{
				Type:   "RETURN",
				Reason: "size does not fit well",
				Items:  []orderdto.ReturnItemRequest{{OrderItemID: fixture.orderItemID.String(), Quantity: 1}},
			})
			if err == nil {
				success.Add(1)
				return
			}
			appErr, ok := apperrors.AsAppError(err)
			if ok && appErr.Kind == apperrors.KindConflict {
				conflicts.Add(1)
				return
			}
			t.Errorf("unexpected return error: %#v", err)
		}()
	}
	wg.Wait()

	if success.Load() != 2 {
		t.Fatalf("success=%d want 2", success.Load())
	}
	if conflicts.Load() != int64(workers-2) {
		t.Fatalf("conflicts=%d want %d", conflicts.Load(), workers-2)
	}
}

func TestReceiveReturnRestoresStockOnce(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	fixture := seedDeliveredReturnFixture(t, store, 1)
	svc := newIntegrationReturnService(store)

	created, err := svc.Create(ctx, fixture.userID, fixture.orderNumber, orderdto.CreateReturnRequest{
		Type:   "RETURN",
		Reason: "size does not fit well",
		Items:  []orderdto.ReturnItemRequest{{OrderItemID: fixture.orderItemID.String(), Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	returnID := uuid.MustParse(created.ID)
	approved, err := svc.Decide(ctx, fixture.adminID, returnID, orderdto.DecideReturnRequest{Status: "APPROVED"})
	if err != nil {
		t.Fatalf("approve: %v", err)
	}

	var stockBefore int
	if err := store.Pool().QueryRow(ctx, `SELECT stock FROM product_variants WHERE id = $1`, fixture.variantID).Scan(&stockBefore); err != nil {
		t.Fatalf("stock: %v", err)
	}

	resellable := true
	payload := orderdto.ReceiveReturnRequest{
		Items: []orderdto.ReceiveReturnItemRequest{{ReturnItemID: approved.Items[0].ID, IsResellable: &resellable}},
	}
	if _, err := svc.Receive(ctx, fixture.adminID, returnID, payload); err != nil {
		t.Fatalf("receive: %v", err)
	}
	if _, err := svc.Receive(ctx, fixture.adminID, returnID, payload); err == nil {
		t.Fatal("second receive must fail")
	}

	var stockAfter int
	if err := store.Pool().QueryRow(ctx, `SELECT stock FROM product_variants WHERE id = $1`, fixture.variantID).Scan(&stockAfter); err != nil {
		t.Fatalf("stock after: %v", err)
	}
	if stockAfter != stockBefore+1 {
		t.Fatalf("stock=%d want %d", stockAfter, stockBefore+1)
	}

	var refundAmount int64
	var method, status string
	if err := store.Pool().QueryRow(ctx, `
		SELECT amount, method, status FROM refunds WHERE return_request_id = $1
	`, returnID).Scan(&refundAmount, &method, &status); err != nil {
		t.Fatalf("refund: %v", err)
	}
	if refundAmount != 100000 || method != "MANUAL" || status != "AWAITING_MANUAL" {
		t.Fatalf("refund amount=%d method=%s status=%s", refundAmount, method, status)
	}
}

type returnFixtureIDs struct {
	userID      uuid.UUID
	adminID     uuid.UUID
	variantID   uuid.UUID
	orderItemID uuid.UUID
	orderNumber string
}

func newIntegrationReturnService(store *postgres.Store) *orderservice.ReturnService {
	catalog := catalogservice.NewCatalogService(catalogrepo.NewCatalogRepository(store), &noopCache{}, zerolog.Nop())
	return orderservice.NewReturnService(
		orderrepo.NewOrderRepository(store),
		orderrepo.NewReturnRepository(store),
		catalog,
		catalog,
		integrationRefundGateway{},
		store,
		zerolog.Nop(),
	)
}

type integrationRefundGateway struct{}

func (integrationRefundGateway) RefundTransaction(_ context.Context, _ midtrans.RefundRequest) midtrans.RefundAttempt {
	return midtrans.RefundAttempt{Kind: midtrans.RefundAttemptFailed, FailureReason: "midtrans should not be called"}
}

func (integrationRefundGateway) LookupRefundKey(context.Context, string, string) (bool, int64, error) {
	return false, 0, nil
}

func seedDeliveredReturnFixture(t *testing.T, store *postgres.Store, quantity int) returnFixtureIDs {
	t.Helper()
	ctx := context.Background()
	userID, _, variantID := seedCheckoutFixture(t, store, 3)
	adminID := uuid.New()
	orderID := uuid.New()
	orderItemID := uuid.New()
	orderNumber := fmt.Sprintf("SV-RET-%s", uuid.NewString()[:8])
	suffix := uuid.NewString()[:8]

	cleanupFixture(t, store,
		fixtureStmt{`DELETE FROM refunds WHERE order_id = $1`, []any{orderID}},
		fixtureStmt{`DELETE FROM return_request_items WHERE return_request_id IN (SELECT id FROM return_requests WHERE order_id = $1)`, []any{orderID}},
		fixtureStmt{`DELETE FROM return_requests WHERE order_id = $1`, []any{orderID}},
		fixtureStmt{`DELETE FROM order_items WHERE order_id = $1`, []any{orderID}},
		fixtureStmt{`DELETE FROM orders WHERE id = $1`, []any{orderID}},
		fixtureStmt{`DELETE FROM users WHERE id = $1`, []any{adminID}},
	)

	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO users (id, name, email, password_hash, role) VALUES ($1, 'Return Admin', $2, 'x', 'admin')
	`, adminID, fmt.Sprintf("return-admin-%s@example.com", suffix)); err != nil {
		t.Fatalf("admin: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO orders (
			id, order_number, user_id, shipping_address_snapshot,
			items_subtotal, shipping_fee, discount_amount, total_amount, status,
			payment_type, paid_at, delivered_at, created_at, updated_at
		) VALUES (
			$1, $2, $3,
			'{"recipient_name":"Ada","phone":"0812","street_address":"Jl","city":"Jkt","postal_code":"10110"}'::jsonb,
			$4, 15000, 0, $5, 'DELIVERED',
			'bank_transfer', NOW(), NOW(), NOW(), NOW()
		)
	`, orderID, orderNumber, userID, int64(quantity)*100000, int64(quantity)*100000+15000); err != nil {
		t.Fatalf("order: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO order_items (
			id, order_id, product_variant_id, product_name_snapshot, size_snapshot, unit_price, quantity, subtotal
		) VALUES ($1, $2, $3, 'Return Shoe', '42', 100000, $4, $5)
	`, orderItemID, orderID, variantID, quantity, int64(quantity)*100000); err != nil {
		t.Fatalf("item: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `
		UPDATE product_variants SET stock = stock - $2 WHERE id = $1
	`, variantID, quantity); err != nil {
		t.Fatalf("stock: %v", err)
	}

	return returnFixtureIDs{
		userID: userID, adminID: adminID, variantID: variantID,
		orderItemID: orderItemID, orderNumber: orderNumber,
	}
}
