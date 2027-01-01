package entity

import "testing"

func TestIsOrderEmailStatus(t *testing.T) {
	t.Parallel()

	emailed := []Status{StatusPaid, StatusCancelled, StatusExpired, StatusFailed, StatusShipped, StatusDelivered}
	for _, status := range emailed {
		if !IsOrderEmailStatus(status) {
			t.Fatalf("%s should send an order email", status)
		}
	}
	if IsOrderEmailStatus(StatusPending) || IsOrderEmailStatus(StatusProcessing) {
		t.Fatal("pending and processing must not send an order email")
	}
}

func TestEmailConfirmationState(t *testing.T) {
	t.Parallel()

	if status, ok := EmailConfirmationStatus(StatusProcessing); !ok || status != StatusPaid {
		t.Fatalf("processing confirmation=%s ok=%v", status, ok)
	}
	if _, ok := EmailConfirmationStatus(StatusPending); ok {
		t.Fatal("pending must not describe a sent confirmation")
	}
	if got := EmailConfirmationState(false, false, false); got != EmailConfirmationNone {
		t.Fatalf("missing row=%s", got)
	}
	if got := EmailConfirmationState(true, false, false); got != EmailConfirmationPending {
		t.Fatalf("unsent row=%s", got)
	}
	if got := EmailConfirmationState(true, false, true); got != EmailConfirmationUnconfirmed {
		t.Fatalf("started row=%s", got)
	}
	if got := EmailConfirmationState(true, true, true); got != EmailConfirmationSent {
		t.Fatalf("sent row=%s", got)
	}
}

func TestOrderReachedEmailStatus(t *testing.T) {
	t.Parallel()

	if !OrderReachedEmailStatus(StatusProcessing, StatusPaid) {
		t.Fatal("processing order should still allow a missed paid email")
	}
	if OrderReachedEmailStatus(StatusCancelled, StatusPaid) {
		t.Fatal("cancelled order must not send a paid email")
	}
	if !OrderReachedEmailStatus(StatusDelivered, StatusShipped) {
		t.Fatal("delivered order should still allow a missed shipped email")
	}
	if OrderReachedEmailStatus(StatusPaid, StatusShipped) {
		t.Fatal("paid order must not send a shipped email")
	}
}
