package integration_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	couponrepo "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/repository"
	couponservice "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/service"
	orderdto "github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	orderservice "github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func TestConcurrentCheckoutHonorsCouponUsageLimit(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()

	const workers = 10
	variantID, users := seedCouponQuotaFixture(t, store, workers)
	couponCode := "RACE" + uuid.NewString()[:8]
	couponID := uuid.New()
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO coupons (
			id, code, discount_type, discount_value, min_subtotal, usage_limit, per_user_limit,
			starts_at, ends_at, is_active
		) VALUES ($1, $2, 'FIXED', 10000, 0, 1, 1, NOW() - INTERVAL '1 hour', NOW() + INTERVAL '1 day', TRUE)
	`, couponID, couponCode); err != nil {
		t.Fatalf("seed coupon: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = store.Pool().Exec(cleanupCtx, `DELETE FROM coupon_redemptions WHERE coupon_id = $1`, couponID)
		_, _ = store.Pool().Exec(cleanupCtx, `DELETE FROM coupons WHERE id = $1`, couponID)
	})

	catalogService := catalogservice.NewCatalogService(
		catalogrepo.NewCatalogRepository(store),
		&noopCache{},
		zerolog.Nop(),
	)
	svc := orderservice.NewOrderService(
		orderrepo.NewOrderRepository(store),
		addressLookup{store: store},
		userLookup{store: store},
		catalogService,
		catalogService,
		catalogService,
		stubSnap{},
		orderrepo.NewShippingRateRepository(store),
		store,
		zerolog.Nop(),
	)
	svc.SetCoupons(couponservice.NewCouponService(couponrepo.NewCouponRepository(store)))

	var success atomic.Int64
	var rejected atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		user := users[i]
		go func() {
			defer wg.Done()
			_, err := svc.Checkout(ctx, user.userID, orderdto.CheckoutRequest{
				AddressID:  user.addressID,
				CouponCode: couponCode,
				Items: []orderdto.CheckoutItemRequest{{
					ProductVariantID: variantID,
					Quantity:         1,
				}},
			})
			if err == nil {
				success.Add(1)
				return
			}
			appErr, ok := apperrors.AsAppError(err)
			if ok && appErr.Kind == apperrors.KindValidation && appErr.Message == "coupon cannot be applied" {
				rejected.Add(1)
				return
			}
			t.Errorf("unexpected checkout error: %#v", err)
		}()
	}
	wg.Wait()

	if success.Load() != 1 {
		t.Fatalf("success=%d want 1", success.Load())
	}
	if rejected.Load() != int64(workers-1) {
		t.Fatalf("rejected=%d want %d", rejected.Load(), workers-1)
	}

	var redemptions int
	if err := store.Pool().QueryRow(ctx, `SELECT COUNT(*) FROM coupon_redemptions WHERE coupon_id = $1`, couponID).Scan(&redemptions); err != nil {
		t.Fatalf("count redemptions: %v", err)
	}
	if redemptions != 1 {
		t.Fatalf("redemptions=%d want 1", redemptions)
	}
}

type couponQuotaUser struct {
	userID    uuid.UUID
	addressID uuid.UUID
}

func seedCouponQuotaFixture(t *testing.T, store *postgres.Store, workers int) (uuid.UUID, []couponQuotaUser) {
	t.Helper()
	ctx := context.Background()
	variantID := uuid.New()
	categoryID := uuid.New()
	productID := uuid.New()
	suffix := uuid.NewString()[:8]
	users := make([]couponQuotaUser, 0, workers)

	if _, err := store.Pool().Exec(ctx, `INSERT INTO categories (id, name, slug) VALUES ($1, $2, $3)`,
		categoryID, "Coupon Race "+suffix, "coupon-race-"+suffix); err != nil {
		t.Fatalf("seed category: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
		VALUES ($1, $2, $3, $4, 'SneakVault', 'Coupon race fixture shoe for quota checks.', 100000, TRUE)
	`, productID, categoryID, "Coupon Shoe "+suffix, "coupon-shoe-"+suffix); err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO product_variants (id, product_id, size, sku, stock) VALUES ($1, $2, '42', $3, $4)
	`, variantID, productID, "CSKU-"+suffix, workers); err != nil {
		t.Fatalf("seed variant: %v", err)
	}

	for i := 0; i < workers; i++ {
		userID := uuid.New()
		addressID := uuid.New()
		if _, err := store.Pool().Exec(ctx, `
			INSERT INTO users (id, name, email, password_hash, role) VALUES ($1, 'Coupon Racer', $2, 'x', 'member')
		`, userID, fmt.Sprintf("coupon-race-%s-%d@example.com", suffix, i)); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		if _, err := store.Pool().Exec(ctx, `
			INSERT INTO addresses (id, user_id, recipient_name, phone, street_address, city, postal_code, is_default)
			VALUES ($1, $2, 'Ada', '0812', 'Jl Mawar', 'Jakarta', '10110', TRUE)
		`, addressID, userID); err != nil {
			t.Fatalf("seed address: %v", err)
		}
		users = append(users, couponQuotaUser{userID: userID, addressID: addressID})
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		for _, user := range users {
			_, _ = store.Pool().Exec(cleanupCtx, `
				DELETE FROM coupon_redemptions WHERE order_id IN (SELECT id FROM orders WHERE user_id = $1)
			`, user.userID)
			_, _ = store.Pool().Exec(cleanupCtx, `DELETE FROM orders WHERE user_id = $1`, user.userID)
			_, _ = store.Pool().Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, user.userID)
		}
		_, _ = store.Pool().Exec(cleanupCtx, `DELETE FROM products WHERE id = $1`, productID)
		_, _ = store.Pool().Exec(cleanupCtx, `DELETE FROM categories WHERE id = $1`, categoryID)
	})

	return variantID, users
}
