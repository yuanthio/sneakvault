package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	couponentity "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/entity"
	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type stubCheckoutCoupon struct {
	code       string
	discount   int64
	quoteErr   error
	redeemErr  error
	redeemed   []uuid.UUID
	restored   []uuid.UUID
	quoteCalls int
}

func (s *stubCheckoutCoupon) Quote(_ context.Context, _ uuid.UUID, code string, itemsSubtotal int64) (couponentity.AppliedCoupon, error) {
	s.quoteCalls++
	if s.quoteErr != nil {
		return couponentity.AppliedCoupon{}, s.quoteErr
	}
	if itemsSubtotal <= 0 {
		return couponentity.AppliedCoupon{}, apperrors.Validation("coupon does not apply to this order")
	}
	return couponentity.AppliedCoupon{Code: s.code, DiscountAmount: s.discount}, nil
}

func (s *stubCheckoutCoupon) Redeem(_ context.Context, _, orderID uuid.UUID, code string, itemsSubtotal int64) (couponentity.AppliedCoupon, error) {
	if s.redeemErr != nil {
		return couponentity.AppliedCoupon{}, s.redeemErr
	}
	s.redeemed = append(s.redeemed, orderID)
	return s.Quote(context.Background(), uuid.Nil, code, itemsSubtotal)
}

func (s *stubCheckoutCoupon) RestoreOrder(_ context.Context, orderID uuid.UUID) error {
	s.restored = append(s.restored, orderID)
	return nil
}

func couponCheckoutFixture(t *testing.T, coupons *stubCheckoutCoupon) (*OrderService, *memoryCatalog, *memoryOrderRepo, *stubSnap, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	rates := stubShippingRates{defaultFee: 20_000, fees: map[string]int64{"jakarta": 15_000}}
	svc, catalog, orders, snap, userID, addressID, variantID := shippingCheckoutFixture(t, "Jakarta", rates)
	svc.SetCoupons(coupons)
	return svc, catalog, orders, snap, userID, addressID, variantID
}

func TestQuoteAndCheckoutApplyCouponWithoutDiscountingShipping(t *testing.T) {
	t.Parallel()
	coupons := &stubCheckoutCoupon{code: "SAVE10", discount: 20_000}
	svc, catalog, orders, snap, userID, addressID, variantID := couponCheckoutFixture(t, coupons)

	quote, err := svc.Quote(context.Background(), userID, dto.CheckoutRequest{
		AddressID:  addressID,
		Items:      []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 2}},
		CouponCode: "save10",
	})
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if quote.ItemsSubtotal != 200_000 || quote.DiscountAmount != 20_000 || quote.ShippingFee != 15_000 || quote.TotalAmount != 195_000 {
		t.Fatalf("quote=%#v", quote)
	}
	if quote.CouponCode != "SAVE10" {
		t.Fatalf("coupon_code=%q", quote.CouponCode)
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("quote must not reserve stock, got %d", catalog.stock[variantID])
	}
	if len(coupons.redeemed) != 0 {
		t.Fatal("quote must not redeem a coupon")
	}

	resp, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID:  addressID,
		Items:      []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 2}},
		CouponCode: "SAVE10",
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if resp.TotalAmount != 195_000 || resp.DiscountAmount != 20_000 || resp.ShippingFee != 15_000 {
		t.Fatalf("checkout=%#v", resp)
	}
	if snap.lastReq.GrossAmount != 195_000 {
		t.Fatalf("snap gross=%d", snap.lastReq.GrossAmount)
	}
	var itemSum int64
	foundDiscount := false
	for _, item := range snap.lastReq.Items {
		itemSum += item.Price * int64(item.Quantity)
		if item.ID == "discount" && item.Price == -20_000 {
			foundDiscount = true
		}
	}
	if !foundDiscount || itemSum != 195_000 {
		t.Fatalf("snap items=%#v sum=%d", snap.lastReq.Items, itemSum)
	}
	if len(coupons.redeemed) != 1 {
		t.Fatalf("redeemed=%v", coupons.redeemed)
	}
	if len(orders.orders) != 1 {
		t.Fatalf("orders=%d", len(orders.orders))
	}
}

func TestCheckoutIgnoresClientDiscountAmount(t *testing.T) {
	t.Parallel()
	coupons := &stubCheckoutCoupon{code: "SAVE10", discount: 20_000}
	svc, _, _, snap, userID, addressID, variantID := couponCheckoutFixture(t, coupons)

	raw := []byte(`{
		"address_id":"` + addressID.String() + `",
		"items":[{"product_variant_id":"` + variantID.String() + `","quantity":1}],
		"coupon_code":"SAVE10",
		"discount_amount":1,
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
	if resp.DiscountAmount != 20_000 || resp.TotalAmount != 95_000 {
		t.Fatalf("client discount leaked: %#v", resp)
	}
	if snap.lastReq.GrossAmount != 95_000 {
		t.Fatalf("snap gross=%d", snap.lastReq.GrossAmount)
	}
}

func TestCheckoutRejectsInvalidCouponWithoutKeepingStock(t *testing.T) {
	t.Parallel()
	coupons := &stubCheckoutCoupon{quoteErr: apperrors.Validation("coupon has expired")}
	svc, catalog, orders, _, userID, addressID, variantID := couponCheckoutFixture(t, coupons)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID:  addressID,
		Items:      []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
		CouponCode: "OLD",
	})
	if err == nil {
		t.Fatal("expected expired coupon rejection")
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("invalid coupon must not reserve stock, got %d", catalog.stock[variantID])
	}
	if len(orders.orders) != 0 {
		t.Fatalf("invalid coupon created orders=%d", len(orders.orders))
	}
}

func TestCancelRestoresCouponUsage(t *testing.T) {
	t.Parallel()
	owner := uuid.New()
	orders := newMemoryOrderRepo()
	catalog := newMemoryCatalog()
	variantID, orderNumber := seedReservedPendingOrder(t, orders, catalog, owner, 2, 5)
	coupons := &stubCheckoutCoupon{code: "SAVE10", discount: 20_000}
	svc := NewOrderService(
		orders,
		stubAddressReader{},
		stubUserReader{user: &memberentity.User{}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		zeroShippingRates(),
		passthroughTX{},
		zerolog.Nop(),
	)
	svc.SetCoupons(coupons)

	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if len(coupons.restored) != 1 {
		t.Fatalf("restored=%v", coupons.restored)
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("stock=%d", catalog.stock[variantID])
	}
	if _, err := svc.Cancel(context.Background(), owner, orderNumber); err != nil {
		t.Fatalf("second cancel: %v", err)
	}
	if len(coupons.restored) != 1 {
		t.Fatalf("idempotent cancel restored twice: %v", coupons.restored)
	}
}

func TestCheckoutCompensatesCouponWhenSnapFails(t *testing.T) {
	t.Parallel()
	coupons := &stubCheckoutCoupon{code: "SAVE10", discount: 10_000}
	svc, catalog, orders, snap, userID, addressID, variantID := couponCheckoutFixture(t, coupons)
	snap.err = apperrors.Internal("midtrans down", nil)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID:  addressID,
		Items:      []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
		CouponCode: "SAVE10",
	})
	if err == nil {
		t.Fatal("expected snap failure")
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("stock should be restored, got %d", catalog.stock[variantID])
	}
	if len(coupons.redeemed) != 1 || len(coupons.restored) != 1 {
		t.Fatalf("redeemed=%v restored=%v", coupons.redeemed, coupons.restored)
	}
	for _, order := range orders.orders {
		if order.Status != entity.StatusFailed {
			t.Fatalf("status=%s", order.Status)
		}
	}
}

func TestQuoteCapsFullDiscountWhenShippingIsFree(t *testing.T) {
	t.Parallel()
	coupons := &stubCheckoutCoupon{code: "FULL", discount: 100_000}
	rates := stubShippingRates{defaultFee: 0, fees: map[string]int64{}}
	svc, _, _, snap, userID, addressID, variantID := shippingCheckoutFixture(t, "Bandung", rates)
	svc.SetCoupons(coupons)

	quote, err := svc.Quote(context.Background(), userID, dto.CheckoutRequest{
		AddressID:  addressID,
		Items:      []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
		CouponCode: "FULL",
	})
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if quote.DiscountAmount != 99_999 || quote.ShippingFee != 0 || quote.TotalAmount != 1 {
		t.Fatalf("quote=%#v", quote)
	}

	resp, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID:  addressID,
		Items:      []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
		CouponCode: "FULL",
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if resp.DiscountAmount != 99_999 || resp.TotalAmount != 1 {
		t.Fatalf("checkout=%#v", resp)
	}
	if snap.lastReq.GrossAmount != 1 {
		t.Fatalf("snap gross=%d", snap.lastReq.GrossAmount)
	}
}

func TestQuoteWithoutCouponLeavesDiscountZero(t *testing.T) {
	t.Parallel()
	rates := stubShippingRates{defaultFee: 20_000, fees: map[string]int64{"jakarta": 15_000}}
	svc, _, _, _, userID, addressID, variantID := shippingCheckoutFixture(t, "Jakarta", rates)
	quote, err := svc.Quote(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if quote.DiscountAmount != 0 || quote.CouponCode != "" || quote.TotalAmount != 115_000 {
		t.Fatalf("quote=%#v", quote)
	}
}
