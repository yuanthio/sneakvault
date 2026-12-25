package entity

import (
	"testing"
	"time"
)

func TestNormalizeAndValidCode(t *testing.T) {
	t.Parallel()
	if got := NormalizeCode("  save10 "); got != "SAVE10" {
		t.Fatalf("normalized=%q", got)
	}
	if !ValidCode("SAVE-10") || ValidCode("ab") || ValidCode("SAVE 10") || ValidCode("SAVE$10") {
		t.Fatal("code validation mismatch")
	}
}

func TestDiscountAmountPercentFixedAndCap(t *testing.T) {
	t.Parallel()

	percent := Coupon{DiscountType: TypePercent, DiscountValue: 10}
	got, ok := DiscountAmount(percent, 200_000)
	if !ok || got != 20_000 {
		t.Fatalf("percent discount=%d ok=%v", got, ok)
	}

	capped := Coupon{DiscountType: TypePercent, DiscountValue: 50, MaxDiscount: ptrInt64(30_000)}
	got, ok = DiscountAmount(capped, 200_000)
	if !ok || got != 30_000 {
		t.Fatalf("capped discount=%d ok=%v", got, ok)
	}

	fixed := Coupon{DiscountType: TypeFixed, DiscountValue: 250_000}
	got, ok = DiscountAmount(fixed, 200_000)
	if !ok || got != 200_000 {
		t.Fatalf("fixed discount must not exceed subtotal, got %d ok=%v", got, ok)
	}

	tiny := Coupon{DiscountType: TypePercent, DiscountValue: 1}
	if _, ok := DiscountAmount(tiny, 50); ok {
		t.Fatal("percent that floors to zero must be rejected")
	}
}

func TestCouponWindowOpenInclusive(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	coupon := Coupon{StartsAt: start, EndsAt: end}
	if !coupon.WindowOpen(start) || !coupon.WindowOpen(end) {
		t.Fatal("window bounds must be inclusive")
	}
	if coupon.WindowOpen(start.Add(-time.Second)) || coupon.WindowOpen(end.Add(time.Second)) {
		t.Fatal("outside window must be closed")
	}
}

func ptrInt64(v int64) *int64 { return &v }
