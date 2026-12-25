package entity

import "testing"

func TestCityKeyIsCaseInsensitiveAndTrimmed(t *testing.T) {
	t.Parallel()
	if CityKey("  Jakarta  Selatan ") != "jakarta selatan" {
		t.Fatalf("city key=%q", CityKey("  Jakarta  Selatan "))
	}
	if DisplayCity("  Jakarta  Selatan ") != "Jakarta Selatan" {
		t.Fatalf("display city=%q", DisplayCity("  Jakarta  Selatan "))
	}
}

func TestValidateShippingCityAndFee(t *testing.T) {
	t.Parallel()
	if ValidateShippingCity("J") || ValidateShippingCity(" ") {
		t.Fatal("short city should be rejected")
	}
	if !ValidateShippingCity("Bandung") {
		t.Fatal("valid city rejected")
	}
	if ValidateShippingFee(-1) || ValidateShippingFee(MaxShippingFee+1) {
		t.Fatal("invalid fee accepted")
	}
	if !ValidateShippingFee(0) || !ValidateShippingFee(20_000) {
		t.Fatal("valid fee rejected")
	}
}

func TestOrderTotalAndOverflow(t *testing.T) {
	t.Parallel()
	total, ok := OrderTotal(100_000, 0, 20_000)
	if !ok || total != 120_000 {
		t.Fatalf("total=%d ok=%v", total, ok)
	}
	discounted, ok := OrderTotal(100_000, 15_000, 20_000)
	if !ok || discounted != 105_000 {
		t.Fatalf("discounted total=%d ok=%v", discounted, ok)
	}
	if _, ok := OrderTotal(100_000, 100_001, 20_000); ok {
		t.Fatal("discount above subtotal should fail")
	}
	if got := CapDiscountForMinPayable(100_000, 100_000, 0); got != 99_999 {
		t.Fatalf("free-shipping full discount cap=%d", got)
	}
	if got := CapDiscountForMinPayable(100_000, 100_000, 20_000); got != 100_000 {
		t.Fatalf("paid shipping should keep full product discount, got %d", got)
	}
	if got := CapDiscountForMinPayable(1, 1, 0); got != 0 {
		t.Fatalf("unpayable coupon should drop to zero discount, got %d", got)
	}
	if _, ok := AddMoney(-1, 1); ok {
		t.Fatal("negative money should fail")
	}
	if _, ok := CheckedLineSubtotal(1<<62, 4); ok {
		t.Fatal("overflow subtotal should fail")
	}
}
