package service

import (
	"context"
	"errors"
	"testing"

	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type fakeGateway struct {
	result *midtrans.SnapResult
	err    error
	seen   midtrans.SnapRequest
}

func (f *fakeGateway) CreateSnapTransaction(_ context.Context, req midtrans.SnapRequest) (*midtrans.SnapResult, error) {
	f.seen = req
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestPaymentServiceCreateSnapTransaction(t *testing.T) {
	t.Parallel()

	gw := &fakeGateway{result: &midtrans.SnapResult{Token: "tok", RedirectURL: "https://pay.test"}}
	svc := NewPaymentService(gw)

	got, err := svc.CreateSnapTransaction(context.Background(), midtrans.SnapRequest{
		OrderID:     "SV-1",
		GrossAmount: 150000,
	})
	if err != nil {
		t.Fatalf("create snap: %v", err)
	}
	if got.Token != "tok" || gw.seen.OrderID != "SV-1" {
		t.Fatalf("unexpected result %#v seen %#v", got, gw.seen)
	}
}

func TestPaymentServiceCreateSnapTransactionWrapsGatewayError(t *testing.T) {
	t.Parallel()

	svc := NewPaymentService(&fakeGateway{err: errors.New("network")})
	_, err := svc.CreateSnapTransaction(context.Background(), midtrans.SnapRequest{
		OrderID:     "SV-1",
		GrossAmount: 1,
	})
	if err == nil {
		t.Fatal("expected error")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindInternal {
		t.Fatalf("expected internal app error, got %#v", err)
	}
}

func TestPaymentServiceRejectsEmptyToken(t *testing.T) {
	t.Parallel()

	svc := NewPaymentService(&fakeGateway{result: &midtrans.SnapResult{Token: ""}})
	_, err := svc.CreateSnapTransaction(context.Background(), midtrans.SnapRequest{
		OrderID:     "SV-1",
		GrossAmount: 1,
	})
	if err == nil {
		t.Fatal("expected empty token error")
	}
}
