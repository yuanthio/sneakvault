package midtrans

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// RefundAttemptKind classifies a Midtrans refund call.
type RefundAttemptKind string

const (
	RefundAttemptSucceeded RefundAttemptKind = "succeeded"
	RefundAttemptFailed    RefundAttemptKind = "failed"
	RefundAttemptUncertain RefundAttemptKind = "uncertain"
)

// RefundAttempt is the classified result of one Refund API call.
// Uncertain results must be confirmed with a status check before any retry or manual switch.
type RefundAttempt struct {
	Kind          RefundAttemptKind
	RefundKey     string
	Amount        int64
	FailureReason string
	StatusCode    string
}

// RefundRequest is a partial or full Midtrans refund. Amount is required so Midtrans
// does not refund the whole transaction, including shipping.
type RefundRequest struct {
	OrderID   string
	RefundKey string
	Amount    int64
	Reason    string
}

type refundAPIResponse struct {
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	OrderID           string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	RefundAmount      string `json:"refund_amount"`
	RefundKey         string `json:"refund_key"`
}

type refundStatusResponse struct {
	StatusCode        string            `json:"status_code"`
	OrderID           string            `json:"order_id"`
	TransactionStatus string            `json:"transaction_status"`
	Refunds           []refundStatusRow `json:"refunds"`
}

type refundStatusRow struct {
	RefundAmount string `json:"refund_amount"`
	RefundKey    string `json:"refund_key"`
}

// RefundTransaction calls POST /v2/{order_id}/refund and always sends amount.
func (g *Gateway) RefundTransaction(ctx context.Context, req RefundRequest) RefundAttempt {
	if err := ctx.Err(); err != nil {
		return RefundAttempt{Kind: RefundAttemptUncertain, FailureReason: "refund request cancelled"}
	}
	orderID := strings.TrimSpace(req.OrderID)
	refundKey := strings.TrimSpace(req.RefundKey)
	if orderID == "" || refundKey == "" || req.Amount < 1 {
		return RefundAttempt{Kind: RefundAttemptFailed, FailureReason: "refund order, key, and amount are required"}
	}

	payload, err := json.Marshal(map[string]any{
		"refund_key": refundKey,
		"amount":     req.Amount,
		"reason":     truncateReason(req.Reason),
	})
	if err != nil {
		return RefundAttempt{Kind: RefundAttemptFailed, FailureReason: "failed to encode refund request"}
	}

	endpoint := g.coreAPIBase() + "/v2/" + url.PathEscape(orderID) + "/refund"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return RefundAttempt{Kind: RefundAttemptUncertain, FailureReason: "failed to build refund request"}
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	if g.serverKey != "" {
		httpReq.SetBasicAuth(g.serverKey, "")
	}

	resp, err := g.httpDoer().Do(httpReq)
	if err != nil {
		return RefundAttempt{Kind: RefundAttemptUncertain, FailureReason: "midtrans refund result is uncertain"}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return RefundAttempt{Kind: RefundAttemptUncertain, FailureReason: "midtrans refund result is uncertain"}
	}

	var parsed refundAPIResponse
	if len(body) > 0 {
		if unmarshalErr := json.Unmarshal(body, &parsed); unmarshalErr != nil {
			if resp.StatusCode >= 500 || resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests {
				return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: strconv.Itoa(resp.StatusCode), FailureReason: "midtrans refund result is uncertain"}
			}
			return RefundAttempt{Kind: RefundAttemptUncertain, FailureReason: "midtrans refund response is unreadable"}
		}
	}

	statusCode := strings.TrimSpace(parsed.StatusCode)
	if statusCode == "" {
		statusCode = strconv.Itoa(resp.StatusCode)
	}
	if resp.StatusCode >= 500 || statusCode == "500" || statusCode == "502" || statusCode == "503" || statusCode == "504" {
		return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, FailureReason: "midtrans refund result is uncertain"}
	}
	if resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests || statusCode == "408" || statusCode == "429" {
		return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, FailureReason: "midtrans refund result is uncertain"}
	}

	if statusCode == "200" && refundStatusAccepted(parsed.TransactionStatus) {
		if parsed.OrderID != "" && !strings.EqualFold(strings.TrimSpace(parsed.OrderID), orderID) {
			return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, FailureReason: "midtrans refund order id mismatch"}
		}
		if key := strings.TrimSpace(parsed.RefundKey); key != "" && key != refundKey {
			return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, FailureReason: "midtrans refund key mismatch"}
		}
		amount, ok := ParseIDRAmount(parsed.RefundAmount)
		if !ok || amount != req.Amount {
			// The call may have moved a different amount. Confirm from transaction status.
			return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, RefundKey: refundKey, FailureReason: "midtrans refund amount needs confirmation"}
		}
		return RefundAttempt{Kind: RefundAttemptSucceeded, StatusCode: statusCode, RefundKey: refundKey, Amount: amount}
	}

	// 406 means this refund_key was already used. The status list decides success.
	if statusCode == "406" {
		return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, RefundKey: refundKey, FailureReason: "duplicate refund key needs status confirmation"}
	}
	if definiteRefundRejection(statusCode, resp.StatusCode) {
		reason := strings.TrimSpace(parsed.StatusMessage)
		if reason == "" {
			reason = "midtrans rejected the refund"
		}
		return RefundAttempt{Kind: RefundAttemptFailed, StatusCode: statusCode, FailureReason: reason}
	}
	return RefundAttempt{Kind: RefundAttemptUncertain, StatusCode: statusCode, FailureReason: "midtrans refund result is uncertain"}
}

// LookupRefundKey reads GET /v2/{order_id}/status and reports whether refundKey is present.
func (g *Gateway) LookupRefundKey(ctx context.Context, orderID, refundKey string) (found bool, amount int64, err error) {
	if err := ctx.Err(); err != nil {
		return false, 0, err
	}
	orderID = strings.TrimSpace(orderID)
	refundKey = strings.TrimSpace(refundKey)
	if orderID == "" || refundKey == "" {
		return false, 0, fmt.Errorf("order id and refund key are required")
	}

	endpoint := g.coreAPIBase() + "/v2/" + url.PathEscape(orderID) + "/status"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, 0, fmt.Errorf("midtrans refund status: %w", err)
	}
	httpReq.Header.Set("Accept", "application/json")
	if g.serverKey != "" {
		httpReq.SetBasicAuth(g.serverKey, "")
	}
	resp, err := g.httpDoer().Do(httpReq)
	if err != nil {
		return false, 0, fmt.Errorf("midtrans refund status: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return false, 0, fmt.Errorf("midtrans refund status: %w", err)
	}
	// A failed status read is not proof that the refund key is absent.
	if resp.StatusCode != http.StatusOK {
		return false, 0, fmt.Errorf("midtrans refund status: unexpected status %d", resp.StatusCode)
	}

	var parsed refundStatusResponse
	if len(body) == 0 {
		return false, 0, fmt.Errorf("midtrans refund status: empty response")
	}
	if unmarshalErr := json.Unmarshal(body, &parsed); unmarshalErr != nil {
		return false, 0, fmt.Errorf("midtrans refund status: invalid response")
	}
	if strings.TrimSpace(parsed.StatusCode) != "200" {
		return false, 0, fmt.Errorf("midtrans refund status: unexpected status code %s", strings.TrimSpace(parsed.StatusCode))
	}
	if !strings.EqualFold(strings.TrimSpace(parsed.OrderID), orderID) {
		return false, 0, fmt.Errorf("midtrans refund status: order id mismatch")
	}
	for _, row := range parsed.Refunds {
		if strings.TrimSpace(row.RefundKey) != refundKey {
			continue
		}
		parsedAmount, ok := ParseIDRAmount(row.RefundAmount)
		if !ok {
			return false, 0, fmt.Errorf("midtrans refund status: invalid refund amount")
		}
		return true, parsedAmount, nil
	}
	return false, 0, nil
}

func (g *Gateway) coreAPIBase() string {
	if base := strings.TrimRight(strings.TrimSpace(g.apiBaseURL), "/"); base != "" {
		return base
	}
	if g.production {
		return "https://api.midtrans.com"
	}
	return "https://api.sandbox.midtrans.com"
}

func (g *Gateway) httpDoer() *http.Client {
	if g.httpClient != nil {
		return g.httpClient
	}
	return http.DefaultClient
}

func refundStatusAccepted(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "refund", "partial_refund":
		return true
	default:
		return false
	}
}

func definiteRefundRejection(statusCode string, httpStatus int) bool {
	switch statusCode {
	case "400", "401", "402", "403", "404", "405", "407", "412", "413", "414":
		return true
	}
	return false
}

// ParseIDRAmount parses a Midtrans amount such as "150000.00" into whole Rupiah.
func ParseIDRAmount(raw string) (int64, bool) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0, false
	}
	rounded := math.Round(value)
	if math.Abs(value-rounded) > 0.001 {
		return 0, false
	}
	if rounded > float64(math.MaxInt64) {
		return 0, false
	}
	return int64(rounded), true
}

func truncateReason(reason string) string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "return request from merchant"
	}
	runes := []rune(reason)
	if len(runes) > 255 {
		return string(runes[:255])
	}
	return reason
}
