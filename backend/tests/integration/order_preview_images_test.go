package integration_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
)

func TestOrderListItemsPreferPrimaryPhotoThenSortOrder(t *testing.T) {
	store := openIntegrationStore(t)
	ctx := context.Background()
	repo := orderrepo.NewOrderRepository(store)

	userID := uuid.New()
	categoryID := uuid.New()
	primaryProductID := uuid.New()
	fallbackProductID := uuid.New()
	emptyProductID := uuid.New()
	primaryVariantID := uuid.New()
	fallbackVariantID := uuid.New()
	emptyVariantID := uuid.New()
	suffix := uuid.NewString()[:8]

	seed := []struct {
		sql  string
		args []any
	}{
		{
			`INSERT INTO users (id, name, email, password_hash, role) VALUES ($1, 'Preview User', $2, 'x', 'member')`,
			[]any{userID, fmt.Sprintf("preview-%s@example.com", suffix)},
		},
		{
			`INSERT INTO categories (id, name, slug) VALUES ($1, $2, $3)`,
			[]any{categoryID, "Preview Cat " + suffix, "preview-cat-" + suffix},
		},
		{
			`INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
			 VALUES ($1, $2, $3, $4, 'SneakVault', 'Preview fixture shoe with a primary photo.', 100000, TRUE)`,
			[]any{primaryProductID, categoryID, "Primary Shoe " + suffix, "primary-shoe-" + suffix},
		},
		{
			`INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
			 VALUES ($1, $2, $3, $4, 'SneakVault', 'Preview fixture shoe without a primary photo.', 100000, TRUE)`,
			[]any{fallbackProductID, categoryID, "Fallback Shoe " + suffix, "fallback-shoe-" + suffix},
		},
		{
			`INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
			 VALUES ($1, $2, $3, $4, 'SneakVault', 'Preview fixture shoe without any photos yet.', 100000, TRUE)`,
			[]any{emptyProductID, categoryID, "Empty Shoe " + suffix, "empty-shoe-" + suffix},
		},
		{
			`INSERT INTO product_variants (id, product_id, size, sku, stock) VALUES ($1, $2, '42', $3, 2)`,
			[]any{primaryVariantID, primaryProductID, "SKU-P-" + suffix},
		},
		{
			`INSERT INTO product_variants (id, product_id, size, sku, stock) VALUES ($1, $2, '42', $3, 2)`,
			[]any{fallbackVariantID, fallbackProductID, "SKU-F-" + suffix},
		},
		{
			`INSERT INTO product_variants (id, product_id, size, sku, stock) VALUES ($1, $2, '42', $3, 2)`,
			[]any{emptyVariantID, emptyProductID, "SKU-E-" + suffix},
		},
		{
			`INSERT INTO product_images (id, product_id, image_url, is_primary, sort_order)
			 VALUES ($1, $2, $3, FALSE, 0), ($4, $2, $5, TRUE, 1)`,
			[]any{uuid.New(), primaryProductID, "https://cdn.example/primary-first.jpg", uuid.New(), "https://cdn.example/primary-main.jpg"},
		},
		{
			`INSERT INTO product_images (id, product_id, image_url, is_primary, sort_order)
			 VALUES ($1, $2, $3, FALSE, 2), ($4, $2, $5, FALSE, 0)`,
			[]any{uuid.New(), fallbackProductID, "https://cdn.example/fallback-later.jpg", uuid.New(), "https://cdn.example/fallback-first.jpg"},
		},
	}
	for _, stmt := range seed {
		if _, err := store.Pool().Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("seed: %v\nsql=%s", err, stmt.sql)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		deletes := []struct {
			sql  string
			args []any
		}{
			{`DELETE FROM orders WHERE user_id = $1`, []any{userID}},
			{`DELETE FROM products WHERE id = ANY($1::uuid[])`, []any{[]string{primaryProductID.String(), fallbackProductID.String(), emptyProductID.String()}}},
			{`DELETE FROM categories WHERE id = $1`, []any{categoryID}},
			{`DELETE FROM users WHERE id = $1`, []any{userID}},
		}
		for _, stmt := range deletes {
			if _, err := store.Pool().Exec(cleanupCtx, stmt.sql, stmt.args...); err != nil {
				t.Errorf("cleanup: %v\nsql=%s", err, stmt.sql)
			}
		}
	})

	first := previewOrder(userID, "SV-PREVIEW-A-"+suffix, []entity.OrderItem{
		{ProductVariantID: primaryVariantID, ProductNameSnapshot: "Primary Shoe", SizeSnapshot: "42", UnitPrice: 100000, Quantity: 1, Subtotal: 100000},
		{ProductVariantID: fallbackVariantID, ProductNameSnapshot: "Fallback Shoe", SizeSnapshot: "42", UnitPrice: 100000, Quantity: 1, Subtotal: 100000},
	})
	second := previewOrder(userID, "SV-PREVIEW-B-"+suffix, []entity.OrderItem{
		{ProductVariantID: emptyVariantID, ProductNameSnapshot: "Empty Shoe", SizeSnapshot: "42", UnitPrice: 100000, Quantity: 1, Subtotal: 100000},
	})
	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("create first order: %v", err)
	}
	if err := repo.Create(ctx, second); err != nil {
		t.Fatalf("create second order: %v", err)
	}

	listed, total, err := repo.ListByUserID(ctx, userID, 20, 0)
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	if total != 2 || len(listed) != 2 {
		t.Fatalf("listed=%d total=%d", len(listed), total)
	}

	byNumber := map[string]entity.Order{}
	for _, order := range listed {
		byNumber[order.OrderNumber] = order
	}
	gotFirst := byNumber[first.OrderNumber]
	if len(gotFirst.Items) != 2 {
		t.Fatalf("first order items=%d", len(gotFirst.Items))
	}
	images := map[string]string{}
	for _, item := range gotFirst.Items {
		images[item.ProductNameSnapshot] = item.PrimaryImage
	}
	if images["Primary Shoe"] != "https://cdn.example/primary-main.jpg" {
		t.Fatalf("primary photo=%q", images["Primary Shoe"])
	}
	if images["Fallback Shoe"] != "https://cdn.example/fallback-first.jpg" {
		t.Fatalf("fallback photo=%q", images["Fallback Shoe"])
	}

	gotSecond := byNumber[second.OrderNumber]
	if len(gotSecond.Items) != 1 || gotSecond.Items[0].PrimaryImage != "" {
		t.Fatalf("empty photo item=%#v", gotSecond.Items)
	}

	detail, err := repo.GetByOrderNumber(ctx, first.OrderNumber)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if len(detail.Items) != 2 {
		t.Fatalf("detail items=%d", len(detail.Items))
	}
}

func previewOrder(userID uuid.UUID, orderNumber string, items []entity.OrderItem) *entity.Order {
	var subtotal int64
	for _, item := range items {
		subtotal += item.Subtotal
	}
	return &entity.Order{
		OrderNumber: orderNumber,
		UserID:      userID,
		ShippingAddressSnapshot: entity.ShippingAddressSnapshot{
			RecipientName: "Ada",
			Phone:         "0812",
			StreetAddress: "Jl Mawar",
			City:          "Jakarta",
			PostalCode:    "10110",
		},
		ItemsSubtotal: subtotal,
		ShippingFee:   0,
		TotalAmount:   subtotal,
		Status:        entity.StatusPaid,
		Items:         items,
	}
}
