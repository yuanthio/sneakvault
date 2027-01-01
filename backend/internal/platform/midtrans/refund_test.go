package midtrans

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

func TestRefundTransactionAlwaysSendsAmount(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/SV-1/refund" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &gotBody); err != nil {
			t.Fatalf("body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status_code":"200","transaction_status":"partial_refund","order_id":"SV-1","refund_amount":"100000.00","refund_key":"ret-1"}`))
	}))
	defer server.Close()

	gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
	gateway.apiBaseURL = server.URL
	gateway.httpClient = server.Client()

	attempt := gateway.RefundTransaction(context.Background(), RefundRequest{
		OrderID: "SV-1", RefundKey: "ret-1", Amount: 100_000, Reason: "return",
	})
	if attempt.Kind != RefundAttemptSucceeded || attempt.Amount != 100_000 {
		t.Fatalf("attempt=%#v", attempt)
	}
	if gotBody["amount"] != float64(100_000) || gotBody["refund_key"] != "ret-1" {
		t.Fatalf("payload=%v", gotBody)
	}
}

func TestRefundTransactionTreatsServerErrorAsUncertain(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"status_code":"502","status_message":"bad gateway"}`))
	}))
	defer server.Close()

	gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
	gateway.apiBaseURL = server.URL
	gateway.httpClient = server.Client()

	attempt := gateway.RefundTransaction(context.Background(), RefundRequest{
		OrderID: "SV-1", RefundKey: "ret-1", Amount: 100_000,
	})
	if attempt.Kind != RefundAttemptUncertain {
		t.Fatalf("attempt=%#v", attempt)
	}
}

func TestLookupRefundKeyMatchesAmount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/SV-1/status" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"status_code":"200","order_id":"SV-1","transaction_status":"partial_refund","refunds":[{"refund_key":"ret-1","refund_amount":"100000.00"}]}`))
	}))
	defer server.Close()

	gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
	gateway.apiBaseURL = server.URL
	gateway.httpClient = server.Client()

	found, amount, err := gateway.LookupRefundKey(context.Background(), "SV-1", "ret-1")
	if err != nil || !found || amount != 100_000 {
		t.Fatalf("found=%v amount=%d err=%v", found, amount, err)
	}
}

func TestLookupRefundKeyTreatsMissingRefundsAsAbsent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status_code":"200","order_id":"SV-1","transaction_status":"settlement"}`))
	}))
	defer server.Close()

	gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
	gateway.apiBaseURL = server.URL
	gateway.httpClient = server.Client()

	found, amount, err := gateway.LookupRefundKey(context.Background(), "SV-1", "ret-1")
	if err != nil || found || amount != 0 {
		t.Fatalf("found=%v amount=%d err=%v", found, amount, err)
	}
}

func TestLookupRefundKeyRejectsFailedStatusReads(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, body: `{"status_code":"401","status_message":"unauthorized"}`},
		{name: "not found", status: http.StatusNotFound, body: `{"status_code":"404","status_message":"not found"}`},
		{name: "body not found", status: http.StatusOK, body: `{"status_code":"404","order_id":"SV-1"}`},
		{name: "empty", status: http.StatusOK, body: ``},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			gateway := New(config.MidtransConfig{ServerKey: "SB-Mid-server-test"})
			gateway.apiBaseURL = server.URL
			gateway.httpClient = server.Client()

			found, amount, err := gateway.LookupRefundKey(context.Background(), "SV-1", "ret-1")
			if err == nil || found || amount != 0 {
				t.Fatalf("found=%v amount=%d err=%v", found, amount, err)
			}
		})
	}
}
