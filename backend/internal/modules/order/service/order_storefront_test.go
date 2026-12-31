package service

import (
	"bytes"
	"context"
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type recordingCatalog struct {
	*memoryCatalog
	reserved  []uuid.UUID
	onReserve func(variantID uuid.UUID)
}

func (c *recordingCatalog) ReserveStock(ctx context.Context, variantID uuid.UUID, quantity int) error {
	c.reserved = append(c.reserved, variantID)
	if c.onReserve != nil {
		c.onReserve(variantID)
	}
	return c.memoryCatalog.ReserveStock(ctx, variantID, quantity)
}

type storefrontOrderFixture struct {
	svc     *OrderService
	catalog *recordingCatalog
	orders  *memoryOrderRepo
	snap    *stubSnap
	userID  uuid.UUID
	req     dto.CheckoutRequest
	variant uuid.UUID
}

func newStorefrontOrderFixture() *storefrontOrderFixture {
	f := &storefrontOrderFixture{
		catalog: &recordingCatalog{memoryCatalog: newMemoryCatalog()},
		orders:  newMemoryOrderRepo(),
		snap:    &stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		userID:  uuid.New(),
		variant: uuid.New(),
	}
	addressID := uuid.New()
	f.catalog.add(f.variant, "Runner", "42", 100_000, 5, true)
	f.svc = NewOrderService(
		f.orders,
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: f.userID, City: "Jakarta"}},
		stubUserReader{user: &memberentity.User{ID: f.userID, Name: "Ada", Email: "ada@example.com"}},
		f.catalog, f.catalog, nil, f.snap, zeroShippingRates(), passthroughTX{}, zerolog.Nop(),
	)
	f.req = dto.CheckoutRequest{AddressID: addressID, Items: []dto.CheckoutItemRequest{{ProductVariantID: f.variant, Quantity: 1}}}
	return f
}

func assertConflict(t *testing.T, err error) {
	t.Helper()
	if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestQuoteAndCheckoutRejectHiddenCategory(t *testing.T) {
	f := newStorefrontOrderFixture()
	f.catalog.variants[f.variant].IsStorefront = false

	_, err := f.svc.Quote(context.Background(), f.userID, f.req)
	assertConflict(t, err)
	_, err = f.svc.Checkout(context.Background(), f.userID, f.req)
	assertConflict(t, err)
	if f.catalog.stock[f.variant] != 5 || len(f.orders.orders) != 0 || f.snap.calls != 0 {
		t.Fatal("hidden product must not reserve stock or create an order")
	}
}

func TestCheckoutRejectsCategoryHiddenMidCheckout(t *testing.T) {
	f := newStorefrontOrderFixture()
	f.catalog.onReserve = func(id uuid.UUID) { f.catalog.variants[id].IsStorefront = false }

	_, err := f.svc.Checkout(context.Background(), f.userID, f.req)
	assertConflict(t, err)
	if len(f.orders.orders) != 0 || f.snap.calls != 0 {
		t.Fatal("order must not be created")
	}
}

func TestCheckoutReservesInFixedOrderAndKeepsCartOrder(t *testing.T) {
	f := newStorefrontOrderFixture()
	low := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	high := uuid.MustParse("ffffffff-0000-0000-0000-000000000001")
	f.catalog.add(low, "Low", "40", 100_000, 5, true)
	f.catalog.add(high, "High", "41", 100_000, 5, true)
	f.catalog.onReserve = func(id uuid.UUID) { f.catalog.variants[id].UnitPrice = 150_000 }
	f.req.Items = []dto.CheckoutItemRequest{{ProductVariantID: high, Quantity: 1}, {ProductVariantID: low, Quantity: 1}}

	resp, err := f.svc.Checkout(context.Background(), f.userID, f.req)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.catalog.reserved) != 2 || bytes.Compare(f.catalog.reserved[0][:], f.catalog.reserved[1][:]) >= 0 {
		t.Fatalf("reservation order=%v", f.catalog.reserved)
	}
	if resp.Items[0].ProductVariantID != high || resp.Items[1].ProductVariantID != low {
		t.Fatalf("cart order changed: %+v", resp.Items)
	}
	if resp.TotalAmount != 300_000 {
		t.Fatalf("total=%d want prices read under lock", resp.TotalAmount)
	}
}

func TestMergeCheckoutItemsRejectsOverflow(t *testing.T) {
	id := uuid.New()
	_, err := mergeCheckoutItems([]dto.CheckoutItemRequest{
		{ProductVariantID: id, Quantity: math.MaxInt32},
		{ProductVariantID: id, Quantity: math.MaxInt},
	})
	if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation, got %v", err)
	}
}

func TestOrderHistoryAndCancelSurviveHiddenCategory(t *testing.T) {
	ctx := context.Background()
	f := newStorefrontOrderFixture()
	resp, err := f.svc.Checkout(ctx, f.userID, f.req)
	if err != nil {
		t.Fatal(err)
	}
	f.catalog.variants[f.variant].IsStorefront = false

	if list, _, err := f.svc.List(ctx, f.userID, 1, 20); err != nil || len(list) != 1 {
		t.Fatalf("history=%+v err=%v", list, err)
	}
	if _, err := f.svc.Get(ctx, f.userID, resp.OrderNumber); err != nil {
		t.Fatalf("detail: %v", err)
	}
	if _, err := f.svc.Cancel(ctx, f.userID, resp.OrderNumber); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if f.catalog.stock[f.variant] != 5 {
		t.Fatalf("stock=%d want 5", f.catalog.stock[f.variant])
	}
}
