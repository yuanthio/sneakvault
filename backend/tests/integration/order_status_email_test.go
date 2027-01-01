package integration_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
)

func TestOrderEmailClaimIsExclusiveUntilReleased(t *testing.T) {
	store := openIntegrationStore(t)
	userID, _, _ := seedCheckoutFixture(t, store, 1)
	orderID := insertEmailOrder(t, store, userID)
	repo := orderrepo.NewOrderEmailRepository(store)
	ctx := context.Background()

	if err := repo.Ensure(ctx, orderID, userID, entity.StatusPaid); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if err := repo.Ensure(ctx, orderID, userID, entity.StatusPaid); err != nil {
		t.Fatalf("duplicate ensure: %v", err)
	}

	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claim, err := repo.Claim(ctx, orderID, entity.StatusPaid, 30*time.Second)
			if err != nil {
				t.Errorf("claim: %v", err)
				return
			}
			if claim != nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("claims won=%d want 1", wins.Load())
	}

	unsent, err := repo.ListUnsentStatuses(ctx, orderID)
	if err != nil {
		t.Fatalf("list unsent: %v", err)
	}
	if len(unsent) != 1 || unsent[0] != entity.StatusPaid {
		t.Fatalf("unsent=%v", unsent)
	}

	claim, err := repo.Claim(ctx, orderID, entity.StatusPaid, 30*time.Second)
	if err != nil {
		t.Fatalf("reclaim before stale: %v", err)
	}
	if claim != nil {
		t.Fatal("fresh claim must stay exclusive")
	}
}

func TestOrderEmailStartedSendIsNotClaimedAgain(t *testing.T) {
	store := openIntegrationStore(t)
	userID, _, _ := seedCheckoutFixture(t, store, 1)
	orderID := insertEmailOrder(t, store, userID)
	repo := orderrepo.NewOrderEmailRepository(store)
	ctx := context.Background()

	if err := repo.Ensure(ctx, orderID, userID, entity.StatusPaid); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	claim, err := repo.Claim(ctx, orderID, entity.StatusPaid, 30*time.Second)
	if err != nil || claim == nil {
		t.Fatalf("claim: %#v err=%v", claim, err)
	}
	if err := repo.MarkSendStarted(ctx, claim.ID); err != nil {
		t.Fatalf("mark started: %v", err)
	}

	again, err := repo.Claim(ctx, orderID, entity.StatusPaid, time.Nanosecond)
	if err != nil {
		t.Fatalf("claim after start: %v", err)
	}
	if again != nil {
		t.Fatal("started send must not be claimed again")
	}
	unsent, err := repo.ListUnsentStatuses(ctx, orderID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(unsent) != 0 {
		t.Fatalf("started send must not stay retryable, got %v", unsent)
	}

	deliveries, err := repo.ListByOrderID(ctx, orderID)
	if err != nil {
		t.Fatalf("list deliveries: %v", err)
	}
	if len(deliveries) != 1 || deliveries[0].Status != entity.StatusPaid || deliveries[0].SendStartedAt == nil || deliveries[0].SentAt != nil {
		t.Fatalf("deliveries=%+v", deliveries)
	}
}

func insertEmailOrder(t *testing.T, store *postgres.Store, userID uuid.UUID) uuid.UUID {
	t.Helper()
	orderID := uuid.New()
	orderNumber := "SV-EMAIL-" + uuid.NewString()[:8]
	execFixture(t, store, `
		INSERT INTO orders (
			id, order_number, user_id, shipping_address_snapshot,
			items_subtotal, shipping_fee, discount_amount, total_amount, status
		) VALUES (
			$1, $2, $3, '{"recipient_name":"Ada","phone":"0812","street_address":"Jl","city":"Jakarta","postal_code":"10110"}'::jsonb,
			100000, 0, 0, 100000, 'PAID'
		)
	`, orderID, orderNumber, userID)
	cleanupFixture(t, store, fixtureStmt{`DELETE FROM orders WHERE id = $1`, []any{orderID}})
	return orderID
}
