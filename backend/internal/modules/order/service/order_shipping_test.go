package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func shippingCheckoutFixture(t *testing.T, city string, rates ShippingRateReader) (*OrderService, *memoryCatalog, *memoryOrderRepo, *stubSnap, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()
	catalog := newMemoryCatalog()
	catalog.add(variantID, "Air Max", "42", 100_000, 5, true)
	orders := newMemoryOrderRepo()
	snap := &stubSnap{result: &midtrans.SnapResult{Token: "snap-token", RedirectURL: "https://snap.test/pay"}}
	svc := NewOrderService(
		orders,
		stubAddressReader{address: &memberentity.Address{
			ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812",
			StreetAddress: "Jl 1", City: city, PostalCode: "10110",
		}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		snap,
		rates,
		passthroughTX{},
		zerolog.Nop(),
	)
	return svc, catalog, orders, snap, userID, addressID, variantID
}

func TestQuoteAndCheckoutUseCityShippingFee(t *testing.T) {
	t.Parallel()
	rates := stubShippingRates{
		defaultFee: 20_000,
		fees:       map[string]int64{"jakarta": 15_000},
	}
	svc, catalog, orders, snap, userID, addressID, variantID := shippingCheckoutFixture(t, "Jakarta", rates)

	quote, err := svc.Quote(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if quote.ItemsSubtotal != 200_000 || quote.ShippingFee != 15_000 || quote.TotalAmount != 215_000 {
		t.Fatalf("quote=%#v", quote)
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("quote must not reserve stock, got %d", catalog.stock[variantID])
	}

	resp, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if resp.ItemsSubtotal != 200_000 || resp.ShippingFee != 15_000 || resp.TotalAmount != 215_000 {
		t.Fatalf("checkout=%#v", resp)
	}
	if snap.lastReq.GrossAmount != 215_000 {
		t.Fatalf("snap gross=%d", snap.lastReq.GrossAmount)
	}
	foundShipping := false
	for _, item := range snap.lastReq.Items {
		if item.ID == "shipping" && item.Price == 15_000 {
			foundShipping = true
		}
	}
	if !foundShipping {
		t.Fatalf("snap items missing shipping: %#v", snap.lastReq.Items)
	}

	detail, err := svc.Get(context.Background(), userID, resp.OrderNumber)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if detail.ItemsSubtotal != 200_000 || detail.ShippingFee != 15_000 || detail.TotalAmount != 215_000 {
		t.Fatalf("detail=%#v", detail)
	}
	admin, err := svc.GetAdmin(context.Background(), resp.OrderNumber)
	if err != nil || admin.ShippingFee != 15_000 {
		t.Fatalf("admin detail=%#v err=%v", admin, err)
	}
	if len(orders.orders) != 1 {
		t.Fatalf("expected one order, got %d", len(orders.orders))
	}
}

func TestCheckoutUsesDefaultFeeAndIgnoresClientShipping(t *testing.T) {
	t.Parallel()
	rates := stubShippingRates{defaultFee: 20_000, fees: map[string]int64{"jakarta": 15_000}}
	svc, _, _, snap, userID, addressID, variantID := shippingCheckoutFixture(t, "Bandung", rates)

	raw := []byte(`{
		"address_id":"` + addressID.String() + `",
		"items":[{"product_variant_id":"` + variantID.String() + `","quantity":1}],
		"shipping_fee":1,
		"total_amount":1
	}`)
	var req dto.CheckoutRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	resp, err := svc.Checkout(context.Background(), userID, req)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if resp.ShippingFee != 20_000 || resp.TotalAmount != 120_000 {
		t.Fatalf("client shipping leaked into total: %#v", resp)
	}
	if snap.lastReq.GrossAmount != 120_000 {
		t.Fatalf("snap gross=%d", snap.lastReq.GrossAmount)
	}
}

func TestQuoteRejectsInsufficientStockWithoutReserving(t *testing.T) {
	t.Parallel()
	rates := stubShippingRates{defaultFee: 20_000, fees: map[string]int64{}}
	svc, catalog, _, _, userID, addressID, variantID := shippingCheckoutFixture(t, "Bandung", rates)

	_, err := svc.Quote(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 6}},
	})
	if err == nil {
		t.Fatal("expected insufficient stock")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict, got %#v", err)
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("quote must not reserve stock, got %d", catalog.stock[variantID])
	}
}

func TestQuoteRejectsForeignAddress(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	svc := NewOrderService(
		newMemoryOrderRepo(),
		stubAddressReader{err: apperrors.Forbidden("address does not belong to user")},
		stubUserReader{user: &memberentity.User{ID: userID}},
		newMemoryCatalog(),
		newMemoryCatalog(),
		nil,
		&stubSnap{},
		zeroShippingRates(),
		passthroughTX{},
		zerolog.Nop(),
	)
	_, err := svc.Quote(context.Background(), userID, dto.CheckoutRequest{
		AddressID: uuid.New(),
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: uuid.New(), Quantity: 1}},
	})
	if err == nil {
		t.Fatal("expected foreign address rejection")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindForbidden {
		t.Fatalf("expected forbidden address, got %#v", err)
	}
}
