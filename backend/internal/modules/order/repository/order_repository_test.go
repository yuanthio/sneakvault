package repository

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
)

func TestOrderItemsQueryPrefersPrimaryThenSortOrder(t *testing.T) {
	t.Parallel()

	if !strings.Contains(orderItemsQuery, "ORDER BY pi.is_primary DESC, pi.sort_order ASC") {
		t.Fatal("preview photo query must prefer the primary image, then the lowest sort_order")
	}
	if !strings.Contains(orderItemsQuery, "ANY($1::uuid[])") {
		t.Fatal("order item query must load a page of orders in one statement")
	}
}

func TestAssignOrderItemsGroupsByOrderID(t *testing.T) {
	t.Parallel()

	firstID := uuid.New()
	secondID := uuid.New()
	orders := []entity.Order{
		{ID: firstID},
		{ID: secondID},
	}
	grouped := map[uuid.UUID][]entity.OrderItem{
		firstID: {
			{OrderID: firstID, ProductNameSnapshot: "Court Classic Low", PrimaryImage: "https://cdn.example/a.jpg"},
			{OrderID: firstID, ProductNameSnapshot: "Court Classic Low", PrimaryImage: "https://cdn.example/a.jpg"},
		},
	}

	assignOrderItems(orders, grouped)

	if len(orders[0].Items) != 2 {
		t.Fatalf("first order items=%d", len(orders[0].Items))
	}
	if orders[0].Items[0].PrimaryImage != "https://cdn.example/a.jpg" {
		t.Fatalf("primary image=%q", orders[0].Items[0].PrimaryImage)
	}
	if orders[1].Items == nil || len(orders[1].Items) != 0 {
		t.Fatalf("missing items must become an empty slice, got %#v", orders[1].Items)
	}
}
