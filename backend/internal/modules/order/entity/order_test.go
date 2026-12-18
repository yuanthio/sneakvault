package entity

import (
	"testing"

	"github.com/google/uuid"
)

func TestLineSubtotal(t *testing.T) {
	t.Parallel()

	if got := LineSubtotal(1_499_000, 2); got != 2_998_000 {
		t.Fatalf("got %d", got)
	}
	if got := LineSubtotal(0, 5); got != 0 {
		t.Fatalf("got %d", got)
	}
}

func TestOrderBelongsTo(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	other := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	order := Order{UserID: userID}
	if !order.BelongsTo(userID) || order.BelongsTo(other) {
		t.Fatal("ownership check failed")
	}
}

func TestOrderTerminalAndReservedStock(t *testing.T) {
	t.Parallel()

	pending := Order{Status: StatusPending}
	if pending.IsTerminal() || !pending.HoldsReservedStock() {
		t.Fatal("pending should hold stock and not be terminal")
	}
	paid := Order{Status: StatusPaid}
	if !paid.IsTerminal() || paid.HoldsReservedStock() {
		t.Fatal("paid should be terminal without reserved stock")
	}
}
