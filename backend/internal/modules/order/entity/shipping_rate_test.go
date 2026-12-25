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
	total, ok := OrderTotal(100_000, 20_000)
	if !ok || total != 120_000 {
		t.Fatalf("total=%d ok=%v", total, ok)
	}
	if _, ok := AddMoney(-1, 1); ok {
		t.Fatal("negative money should fail")
	}
	if _, ok := CheckedLineSubtotal(1<<62, 4); ok {
		t.Fatal("overflow subtotal should fail")
	}
}
