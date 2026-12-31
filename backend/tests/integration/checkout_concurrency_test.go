package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogrepo "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/repository"
	catalogservice "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	orderdto "github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	orderservice "github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
	paymentservice "github.com/yuanthio/sneakvault/backend/internal/modules/payment/service"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type stubSnap struct{}

func (stubSnap) CreateSnapTransaction(_ context.Context, req midtrans.SnapRequest) (*midtrans.SnapResult, error) {
	return &midtrans.SnapResult{
		Token:       "tok-" + req.OrderID,
		RedirectURL: "https://app.sandbox.midtrans.com/snap/v2/vtweb/" + req.OrderID,
	}, nil
}

func (stubSnap) ExpireTransaction(_ context.Context, _ midtrans.SnapRequest) error {
	return nil
}

func (stubSnap) CheckTransaction(_ context.Context, orderID string) (*midtrans.TransactionStatus, error) {
	return &midtrans.TransactionStatus{Found: false, OrderID: orderID}, nil
}

func (stubSnap) CheckSnapTransaction(_ context.Context, _, orderID string) (*midtrans.TransactionStatus, error) {
	return &midtrans.TransactionStatus{Found: false, OrderID: orderID}, nil
}

func (stubSnap) ReconcilePendingOrder(context.Context, string) error {
	return nil
}

type alwaysOKVerifier struct{}

func (alwaysOKVerifier) VerifySignature(_, _, _, _ string) bool { return true }

type noopCache struct{}

func (noopCache) Get(context.Context, string) (string, error) { return "", redis.ErrCacheMiss }
func (noopCache) Set(context.Context, string, string, time.Duration) error {
	return nil
}
func (noopCache) Delete(context.Context, ...string) error { return nil }
func (noopCache) SetIfGeneration(context.Context, string, string, string, string, time.Duration) (bool, error) {
	return true, nil
}
func (noopCache) InvalidateGeneration(context.Context, string, string, time.Duration, ...string) error {
	return nil
}

var _ redis.FencedCacheStore = (*noopCache)(nil)

func TestConcurrentCheckoutAntiOverselling(t *testing.T) {
	store := openIntegrationStore(t)

	ctx := context.Background()
	userID, addressID, variantID := seedCheckoutFixture(t, store, 1)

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

	const workers = 10
	var success atomic.Int64
	var conflicts atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_, err := svc.Checkout(ctx, userID, orderdto.CheckoutRequest{
				AddressID: addressID,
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
			if ok && appErr.Kind == apperrors.KindConflict {
				conflicts.Add(1)
				return
			}
			t.Errorf("unexpected checkout error: %#v", err)
		}()
	}
	wg.Wait()

	if success.Load() != 1 {
		t.Fatalf("success=%d want 1", success.Load())
	}
	if conflicts.Load() != int64(workers-1) {
		t.Fatalf("conflicts=%d want %d", conflicts.Load(), workers-1)
	}

	var stock int
	if err := store.Pool().QueryRow(ctx, `SELECT stock FROM product_variants WHERE id = $1`, variantID).Scan(&stock); err != nil {
		t.Fatalf("stock query: %v", err)
	}
	if stock != 0 {
		t.Fatalf("stock=%d want 0", stock)
	}

	var pendingCount int
	if err := store.Pool().QueryRow(ctx, `
		SELECT COUNT(*) FROM orders WHERE user_id = $1 AND status = 'PENDING'
	`, userID).Scan(&pendingCount); err != nil {
		t.Fatalf("orders query: %v", err)
	}
	if pendingCount != 1 {
		t.Fatalf("pending orders=%d want 1", pendingCount)
	}
}

func TestWebhookDuplicateSettlementIdempotent(t *testing.T) {
	store := openIntegrationStore(t)

	ctx := context.Background()
	userID, _, variantID := seedCheckoutFixture(t, store, 2)

	orderID := uuid.New()
	orderNumber := fmt.Sprintf("SV-INT-%s", uuid.NewString()[:8])
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO orders (
			id, order_number, user_id, shipping_address_snapshot,
			items_subtotal, shipping_fee, total_amount, status, created_at, updated_at
		) VALUES (
			$1, $2, $3,
			'{"recipient_name":"Ada","phone":"0812","street_address":"Jl","city":"Jkt","postal_code":"10110"}'::jsonb,
			200000, 0, 200000, 'PENDING', NOW(), NOW()
		)
	`, orderID, orderNumber, userID); err != nil {
		t.Fatalf("insert order: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `
		INSERT INTO order_items (
			order_id, product_variant_id, product_name_snapshot, size_snapshot, unit_price, quantity, subtotal
		) VALUES ($1, $2, 'Race Shoe', '42', 100000, 2, 200000)
	`, orderID, variantID); err != nil {
		t.Fatalf("insert items: %v", err)
	}
	if _, err := store.Pool().Exec(ctx, `UPDATE product_variants SET stock = stock - 2 WHERE id = $1`, variantID); err != nil {
		t.Fatalf("reserve stock: %v", err)
	}

	catalogService := catalogservice.NewCatalogService(
		catalogrepo.NewCatalogRepository(store),
		&noopCache{},
		zerolog.Nop(),
	)
	pay := paymentservice.NewPaymentService(
		nil,
		alwaysOKVerifier{},
		orderrepo.NewOrderRepository(store),
		catalogService,
		store,
		zerolog.Nop(),
	)

	note := paymentdto.MidtransNotification{
		OrderID:           orderNumber,
		StatusCode:        "200",
		GrossAmount:       "200000.00",
		SignatureKey:      "ok",
		TransactionStatus: "settlement",
		PaymentType:       "qris",
	}
	if err := pay.HandleMidtransNotification(ctx, note); err != nil {
		t.Fatalf("first settlement: %v", err)
	}
	if err := pay.HandleMidtransNotification(ctx, note); err != nil {
		t.Fatalf("duplicate settlement: %v", err)
	}

	var status string
	var stock int
	if err := store.Pool().QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, orderID).Scan(&status); err != nil {
		t.Fatalf("order status: %v", err)
	}
	if status != string(entity.StatusPaid) {
		t.Fatalf("status=%s want PAID", status)
	}
	if err := store.Pool().QueryRow(ctx, `SELECT stock FROM product_variants WHERE id = $1`, variantID).Scan(&stock); err != nil {
		t.Fatalf("stock: %v", err)
	}
	if stock != 0 {
		t.Fatalf("stock=%d want 0 (paid must not release)", stock)
	}
}

type addressLookup struct{ store *postgres.Store }

func (r addressLookup) GetByIDAndUserID(ctx context.Context, addressID, userID uuid.UUID) (*memberentity.Address, error) {
	var a memberentity.Address
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `
		SELECT id, user_id, recipient_name, phone, street_address, city, postal_code, is_default, created_at
		FROM addresses WHERE id = $1 AND user_id = $2
	`, addressID, userID).Scan(
		&a.ID, &a.UserID, &a.RecipientName, &a.Phone, &a.StreetAddress, &a.City, &a.PostalCode, &a.IsDefault, &a.CreatedAt,
	)
	if err != nil {
		return nil, apperrors.NotFound("address not found")
	}
	return &a, nil
}

type userLookup struct{ store *postgres.Store }

func (r userLookup) FindByID(ctx context.Context, id uuid.UUID) (*memberentity.User, error) {
	var u memberentity.User
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `
		SELECT id, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, apperrors.NotFound("user not found")
	}
	return &u, nil
}

func seedCheckoutFixture(t *testing.T, store *postgres.Store, stock int) (userID, addressID, variantID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	userID = uuid.New()
	addressID = uuid.New()
	variantID = uuid.New()
	categoryID := uuid.New()
	productID := uuid.New()
	suffix := uuid.NewString()[:8]
	cleanupFixture(t, store,
		fixtureStmt{`DELETE FROM product_reviews WHERE user_id = $1`, []any{userID}},
		fixtureStmt{`DELETE FROM orders WHERE user_id = $1`, []any{userID}},
		fixtureStmt{`DELETE FROM products WHERE id = $1`, []any{productID}},
		fixtureStmt{`DELETE FROM categories WHERE id = $1`, []any{categoryID}},
		fixtureStmt{`DELETE FROM users WHERE id = $1`, []any{userID}},
	)

	stmts := []struct {
		sql  string
		args []any
	}{
		{
			`INSERT INTO users (id, name, email, password_hash, role) VALUES ($1, 'Race User', $2, 'x', 'member')`,
			[]any{userID, fmt.Sprintf("race-%s@example.com", suffix)},
		},
		{
			`INSERT INTO addresses (id, user_id, recipient_name, phone, street_address, city, postal_code, is_default)
			 VALUES ($1, $2, 'Ada', '0812', 'Jl Mawar', 'Jakarta', '10110', TRUE)`,
			[]any{addressID, userID},
		},
		{
			`INSERT INTO categories (id, name, slug, is_storefront) VALUES ($1, $2, $3, TRUE)`,
			[]any{categoryID, "Race Cat " + suffix, "race-cat-" + suffix},
		},
		{
			`INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
			 VALUES ($1, $2, $3, $4, 'SneakVault', 'Race fixture shoe for checkout concurrency.', 100000, TRUE)`,
			[]any{productID, categoryID, "Race Shoe " + suffix, "race-shoe-" + suffix},
		},
		{
			`INSERT INTO product_variants (id, product_id, size, sku, stock) VALUES ($1, $2, '42', $3, $4)`,
			[]any{variantID, productID, "SKU-" + suffix, stock},
		},
	}
	for _, stmt := range stmts {
		if _, err := store.Pool().Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("seed: %v\nsql=%s", err, stmt.sql)
		}
	}

	return userID, addressID, variantID
}

func findMigrationsPath(t *testing.T) string {
	t.Helper()
	// Relative to this package directory so file:// URLs avoid Windows absolute-path issues.
	candidates := []string{
		filepath.ToSlash(filepath.Join("..", "..", "migrations")),
		"migrations",
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	t.Fatal("migrations directory not found (run go test from backend/)")
	return ""
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
