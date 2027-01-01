package entity

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestReturnWindowOpenInclusiveSevenDays(t *testing.T) {
	delivered := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	if !ReturnWindowOpen(&delivered, delivered.Add(ReturnWindow)) {
		t.Fatal("exactly 7x24h must still be open")
	}
	if ReturnWindowOpen(&delivered, delivered.Add(ReturnWindow+time.Second)) {
		t.Fatal("after 7x24h must be closed")
	}
	if ReturnWindowOpen(nil, delivered) {
		t.Fatal("missing delivered_at must close the window")
	}
}

func TestItemNetValuesSumToNetSubtotal(t *testing.T) {
	first := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	second := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	items := []OrderItem{
		{ID: first, Subtotal: 100_000, Quantity: 1},
		{ID: second, Subtotal: 50_000, Quantity: 1},
	}
	nets, ok := ItemNetValues(items, 150_000, 10_000)
	if !ok {
		t.Fatal("expected discount allocation")
	}
	if nets[first]+nets[second] != 140_000 {
		t.Fatalf("nets=%v", nets)
	}
	if nets[first] < 93_333 || nets[first] > 93_334 || nets[second] < 46_666 || nets[second] > 46_667 {
		t.Fatalf("unexpected split %#v", nets)
	}
}

func TestIncrementalRefundCoversFullNetAcrossPartialReturns(t *testing.T) {
	net := int64(100_000)
	bought := 3
	first, ok := IncrementalItemRefund(net, 0, 1, bought)
	if !ok {
		t.Fatal("first unit")
	}
	second, ok := IncrementalItemRefund(net, 1, 1, bought)
	if !ok {
		t.Fatal("second unit")
	}
	third, ok := IncrementalItemRefund(net, 2, 1, bought)
	if !ok {
		t.Fatal("third unit")
	}
	if first+second+third != net {
		t.Fatalf("partial refunds %d + %d + %d != %d", first, second, third, net)
	}
}

func TestMidtransRefundSupportedMatchesCurrentDocs(t *testing.T) {
	for _, paymentType := range []string{"credit_card", "QRIS", "gopay", "shopeepay", "dana", "ovo", "kredivo", "akulaku"} {
		if !MidtransRefundSupported(paymentType) {
			t.Fatalf("%s should use Midtrans refund", paymentType)
		}
	}
	for _, paymentType := range []string{"", "bank_transfer", "echannel", "cstore"} {
		if MidtransRefundSupported(paymentType) {
			t.Fatalf("%s should use manual refund", paymentType)
		}
	}
}
