package midtrans

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

func TestVerifySignature(t *testing.T) {
	gateway := New(config.MidtransConfig{
		ServerKey: "SB-Mid-server-test",
		ClientKey: "SB-Mid-client-test",
	})

	orderID := "ORDER-1"
	statusCode := "200"
	grossAmount := "150000"
	payload := orderID + statusCode + grossAmount + "SB-Mid-server-test"
	sum := sha512.Sum512([]byte(payload))
	validSignature := hex.EncodeToString(sum[:])

	if !gateway.VerifySignature(orderID, statusCode, grossAmount, validSignature) {
		t.Fatal("expected valid Midtrans signature to pass")
	}
	if gateway.VerifySignature(orderID, statusCode, grossAmount, "tampered") {
		t.Fatal("expected invalid signature to fail")
	}
}

func TestParseMidtransTime(t *testing.T) {
	parsed, ok := ParseMidtransTime("2026-12-23 23:27:04")
	if !ok {
		t.Fatal("expected expiry time to parse")
	}
	if parsed.UTC().Format("2006-01-02 15:04:05") != "2026-12-23 16:27:04" {
		t.Fatalf("parsed=%s", parsed.UTC())
	}
	if _, ok := ParseMidtransTime(""); ok {
		t.Fatal("empty expiry must be ignored")
	}
}

func TestVerifySignatureUsesSignatureSecretKey(t *testing.T) {
	gateway := New(config.MidtransConfig{
		ServerKey:          "SB-Mid-server-api",
		ClientKey:          "SB-Mid-client-test",
		SignatureSecretKey: "sig-secret-abc",
	})

	orderID := "ORDER-2"
	statusCode := "200"
	grossAmount := "99000.00"
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + "sig-secret-abc"))
	valid := hex.EncodeToString(sum[:])

	if !gateway.VerifySignature(orderID, statusCode, grossAmount, valid) {
		t.Fatal("expected signature secret key verification to pass")
	}

	legacy := sha512.Sum512([]byte(orderID + statusCode + grossAmount + "SB-Mid-server-api"))
	legacySig := hex.EncodeToString(legacy[:])
	if !gateway.VerifySignature(orderID, statusCode, grossAmount, legacySig) {
		t.Fatal("expected legacy server-key signature to still pass during rotation")
	}
}

func TestCheckSnapTransactionReadsSettlement(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/snap/v1/transactions/snap-token/status" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status_code":"200","order_id":"SV-SEABANK","transaction_status":"settlement","fraud_status":"accept","payment_type":"bank_transfer","gross_amount":"1399000.00","expiry_time":"2026-12-25 15:35:19"}`))
	}))
	t.Cleanup(server.Close)

	gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
	gateway.snapStatusBaseURL = server.URL
	gateway.httpClient = server.Client()

	status, err := gateway.CheckSnapTransaction(context.Background(), "snap-token", "SV-SEABANK")
	if err != nil {
		t.Fatalf("snap status: %v", err)
	}
	if status == nil || !status.Found || status.TransactionStatus != "settlement" || status.GrossAmount != "1399000.00" {
		t.Fatalf("unexpected status: %+v", status)
	}
	if !status.HasExpiry {
		t.Fatal("expected expiry time")
	}
}

func TestCheckSnapTransactionRejectsOrderMismatch(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status_code":"200","order_id":"SV-OTHER","transaction_status":"settlement","gross_amount":"1399000.00"}`))
	}))
	t.Cleanup(server.Close)

	gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
	gateway.snapStatusBaseURL = server.URL
	gateway.httpClient = server.Client()

	if _, err := gateway.CheckSnapTransaction(context.Background(), "snap-token", "SV-SEABANK"); err == nil {
		t.Fatal("expected order id mismatch")
	}
}
