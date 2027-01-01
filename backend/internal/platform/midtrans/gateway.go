package midtrans

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

// ErrTransactionAlreadyPaid means Midtrans already captured or settled the payment.
var ErrTransactionAlreadyPaid = errors.New("midtrans transaction already paid")

// SnapRequest carries the fields needed to open a Midtrans Snap checkout.
type SnapRequest struct {
	OrderID     string
	GrossAmount int64
	Customer    SnapCustomer
	Items       []SnapItem
	SnapToken   string
}

type SnapCustomer struct {
	FirstName string
	Email     string
	Phone     string
}

type SnapItem struct {
	ID       string
	Name     string
	Price    int64
	Quantity int32
}

// SnapResult is returned after Midtrans accepts a Snap transaction.
type SnapResult struct {
	Token       string
	RedirectURL string
}

// TransactionStatus is the Midtrans Core API status used for payment reconciliation.
// Signature material from the raw Midtrans response is intentionally omitted.
type TransactionStatus struct {
	Found             bool
	OrderID           string
	TransactionStatus string
	FraudStatus       string
	PaymentType       string
	GrossAmount       string
	ExpiryTime        time.Time
	HasExpiry         bool
}

// PaymentGateway is the Midtrans Snap/Core contract used by the order module.
type PaymentGateway interface {
	CreateSnapTransaction(ctx context.Context, req SnapRequest) (*SnapResult, error)
	ExpireTransaction(ctx context.Context, req SnapRequest) error
	CheckTransaction(ctx context.Context, orderID string) (*TransactionStatus, error)
	CheckSnapTransaction(ctx context.Context, snapToken, orderID string) (*TransactionStatus, error)
}

// SignatureVerifier validates Midtrans webhook authenticity.
type SignatureVerifier interface {
	VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool
}

// Gateway adapts midtrans-go Snap and Core APIs for sandbox/production.
type Gateway struct {
	client             snap.Client
	core               coreapi.Client
	serverKey          string
	signatureSecretKey string
	production         bool
	snapStatusBaseURL  string
	apiBaseURL         string
	httpClient         *http.Client
}

// New builds a Snap client from config (sandbox unless IsProduction is true).
func New(cfg config.MidtransConfig) *Gateway {
	env := midtrans.Sandbox
	if cfg.IsProduction {
		env = midtrans.Production
	}

	var client snap.Client
	client.New(cfg.ServerKey, env)

	var core coreapi.Client
	core.New(cfg.ServerKey, env)

	signatureSecret := cfg.SignatureSecretKey
	if signatureSecret == "" {
		// Pre-Oct-2026 Midtrans: signature used Server Key. Keep as fallback.
		signatureSecret = cfg.ServerKey
	}

	// Sandbox defaults to debug logs, which print the Authorization header and response signature.
	// The custom client also attaches the caller context; midtrans-go ignores ConfigOptions.Ctx.
	quietClient := &contextHTTPClient{
		inner: &midtrans.HttpClientImplementation{
			HttpClient: midtrans.DefaultGoHttpClient,
			Logger:     &midtrans.LoggerImplementation{LogLevel: midtrans.LogError},
		},
	}
	client.HttpClient = quietClient
	core.HttpClient = quietClient

	return &Gateway{
		client:             client,
		core:               core,
		serverKey:          cfg.ServerKey,
		signatureSecretKey: signatureSecret,
		production:         cfg.IsProduction,
		httpClient:         midtrans.DefaultGoHttpClient,
	}
}

func (g *Gateway) snapClient(ctx context.Context) snap.Client {
	client := g.client
	client.Options = optionsWithContext(g.client.Options, ctx)
	return client
}

func (g *Gateway) coreClient(ctx context.Context) coreapi.Client {
	client := g.core
	client.Options = optionsWithContext(g.core.Options, ctx)
	return client
}

func (g *Gateway) CreateSnapTransaction(ctx context.Context, req SnapRequest) (*SnapResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if req.OrderID == "" || req.GrossAmount <= 0 {
		return nil, fmt.Errorf("order id and positive gross amount are required")
	}

	items := make([]midtrans.ItemDetails, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, midtrans.ItemDetails{
			ID:    item.ID,
			Name:  item.Name,
			Price: item.Price,
			Qty:   item.Quantity,
		})
	}

	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  req.OrderID,
			GrossAmt: req.GrossAmount,
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: req.Customer.FirstName,
			Email: req.Customer.Email,
			Phone: req.Customer.Phone,
		},
		Items: &items,
	}

	resp, err := g.snapClient(ctx).CreateTransaction(snapReq)
	if err != nil {
		return nil, fmt.Errorf("midtrans create snap: %w", err)
	}
	if resp.Token == "" {
		return nil, fmt.Errorf("midtrans returned empty snap token")
	}

	return &SnapResult{
		Token:       resp.Token,
		RedirectURL: resp.RedirectURL,
	}, nil
}

// ExpireTransaction closes an unpaid Midtrans Snap/Core transaction so it cannot settle later.
func (g *Gateway) ExpireTransaction(ctx context.Context, req SnapRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	orderID := strings.TrimSpace(req.OrderID)
	if orderID == "" {
		return fmt.Errorf("order id is required")
	}

	_, expireErr := g.coreClient(ctx).ExpireTransaction(orderID)
	if expireErr == nil {
		return nil
	}

	closed, paid, pending, missing := g.inspectTransaction(ctx, orderID, req.SnapToken)
	if paid {
		return ErrTransactionAlreadyPaid
	}
	if closed {
		return nil
	}
	if pending {
		return fmt.Errorf("midtrans expire: %s", expireErr.GetMessage())
	}
	if missing {
		// Snap does not create a Core API charge until the customer picks a payment method.
		// Recreating Snap with the same order_id invalidates the previous token and URL.
		if _, recreateErr := g.CreateSnapTransaction(ctx, req); recreateErr != nil {
			closed, paid, pending, missing = g.inspectTransaction(ctx, orderID, req.SnapToken)
			if paid {
				return ErrTransactionAlreadyPaid
			}
			if closed || missing {
				return nil
			}
			if pending {
				if _, retryErr := g.coreClient(ctx).ExpireTransaction(orderID); retryErr == nil {
					return nil
				}
			}
			return fmt.Errorf("midtrans invalidate snap: %w", recreateErr)
		}
		_, paid, pending, _ = g.inspectTransaction(ctx, orderID, req.SnapToken)
		if paid {
			return ErrTransactionAlreadyPaid
		}
		if pending {
			if _, retryErr := g.coreClient(ctx).ExpireTransaction(orderID); retryErr != nil {
				return fmt.Errorf("midtrans expire: %s", retryErr.GetMessage())
			}
		}
		return nil
	}
	return fmt.Errorf("midtrans expire: %s", expireErr.GetMessage())
}

// CheckTransaction reads the official Midtrans status for one order.
// A missing charge is not an error: Snap creates the Core API transaction only after a payment method is chosen.
func (g *Gateway) CheckTransaction(ctx context.Context, orderID string) (*TransactionStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return nil, fmt.Errorf("order id is required")
	}

	status, statusErr := g.coreClient(ctx).CheckTransaction(orderID)
	if statusErr != nil {
		if statusErr.GetStatusCode() == 404 {
			return &TransactionStatus{Found: false, OrderID: orderID}, nil
		}
		return nil, fmt.Errorf("midtrans check transaction: %s", statusErr.GetMessage())
	}
	if status == nil || strings.TrimSpace(status.StatusCode) == "404" {
		return &TransactionStatus{Found: false, OrderID: orderID}, nil
	}
	if !strings.EqualFold(strings.TrimSpace(status.OrderID), orderID) {
		return nil, fmt.Errorf("midtrans check transaction: order id mismatch")
	}

	result := &TransactionStatus{
		Found:             true,
		OrderID:           status.OrderID,
		TransactionStatus: status.TransactionStatus,
		FraudStatus:       status.FraudStatus,
		PaymentType:       status.PaymentType,
		GrossAmount:       status.GrossAmount,
	}
	if expiry, ok := ParseMidtransTime(status.ExpiryTime); ok {
		result.ExpiryTime = expiry
		result.HasExpiry = true
	}
	return result, nil
}

// CheckSnapTransaction reads Snap payment status when Core API has no charge for the merchant order_id.
// Some sandbox methods, including SeaBank VA, settle in Snap while Core still reports the order as missing.
func (g *Gateway) CheckSnapTransaction(ctx context.Context, snapToken, orderID string) (*TransactionStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	snapToken = strings.TrimSpace(snapToken)
	orderID = strings.TrimSpace(orderID)
	if snapToken == "" || orderID == "" {
		return &TransactionStatus{Found: false, OrderID: orderID}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.snapTransactionStatusURL(snapToken), nil)
	if err != nil {
		return nil, fmt.Errorf("midtrans snap status: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if g.serverKey != "" {
		req.SetBasicAuth(g.serverKey, "")
	}

	client := g.httpClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("midtrans snap status: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("midtrans snap status: %w", err)
	}

	var payload snapStatusResponse
	if len(body) > 0 {
		if unmarshalErr := json.Unmarshal(body, &payload); unmarshalErr != nil {
			if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusConflict {
				return &TransactionStatus{Found: false, OrderID: orderID}, nil
			}
			return nil, fmt.Errorf("midtrans snap status: invalid response")
		}
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusConflict || strings.TrimSpace(payload.StatusCode) == "404" {
		return &TransactionStatus{Found: false, OrderID: orderID}, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("midtrans snap status: unexpected status %d", resp.StatusCode)
	}
	if strings.TrimSpace(payload.TransactionStatus) == "" {
		return &TransactionStatus{Found: false, OrderID: orderID}, nil
	}
	if !strings.EqualFold(strings.TrimSpace(payload.OrderID), orderID) {
		return nil, fmt.Errorf("midtrans snap status: order id mismatch")
	}

	result := &TransactionStatus{
		Found:             true,
		OrderID:           payload.OrderID,
		TransactionStatus: payload.TransactionStatus,
		FraudStatus:       payload.FraudStatus,
		PaymentType:       payload.PaymentType,
		GrossAmount:       payload.GrossAmount,
	}
	if expiry, ok := ParseMidtransTime(payload.ExpiryTime); ok {
		result.ExpiryTime = expiry
		result.HasExpiry = true
	}
	return result, nil
}

func (g *Gateway) snapTransactionStatusURL(snapToken string) string {
	base := strings.TrimRight(strings.TrimSpace(g.snapStatusBaseURL), "/")
	if base == "" {
		if g.production {
			base = "https://app.midtrans.com"
		} else {
			base = "https://app.sandbox.midtrans.com"
		}
	}
	return base + "/snap/v1/transactions/" + url.PathEscape(snapToken) + "/status"
}

type snapStatusResponse struct {
	StatusCode        string `json:"status_code"`
	OrderID           string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
	GrossAmount       string `json:"gross_amount"`
	ExpiryTime        string `json:"expiry_time"`
}

// ParseMidtransTime parses Midtrans timestamps, which are recorded in WIB.
func ParseMidtransTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	parsed, err := time.ParseInLocation("2006-01-02 15:04:05", raw, time.FixedZone("WIB", 7*60*60))
	if err != nil {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func (g *Gateway) inspectTransaction(ctx context.Context, orderID, snapToken string) (closed, paid, pending, missing bool) {
	status, err := g.CheckTransaction(ctx, orderID)
	if err != nil {
		return false, false, false, false
	}
	if (status == nil || !status.Found) && strings.TrimSpace(snapToken) != "" {
		status, err = g.CheckSnapTransaction(ctx, snapToken, orderID)
		if err != nil {
			return false, false, false, false
		}
	}
	if status == nil || !status.Found {
		return false, false, false, true
	}
	switch strings.ToLower(strings.TrimSpace(status.TransactionStatus)) {
	case "expire", "cancel", "deny", "failure":
		return true, false, false, false
	case "settlement", "capture":
		return false, true, false, false
	case "pending":
		return false, false, true, false
	default:
		return false, false, false, false
	}
}

// VerifySignature implements Midtrans
// SHA512(order_id + status_code + gross_amount + SignatureSecretKey).
// Also accepts Server Key signatures during key rotation / legacy merchants.
func (g *Gateway) VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool {
	if orderID == "" || statusCode == "" || grossAmount == "" || signatureKey == "" {
		return false
	}
	if matchSignature(orderID, statusCode, grossAmount, g.signatureSecretKey, signatureKey) {
		return true
	}
	if g.serverKey != "" && g.serverKey != g.signatureSecretKey {
		return matchSignature(orderID, statusCode, grossAmount, g.serverKey, signatureKey)
	}
	return false
}

func matchSignature(orderID, statusCode, grossAmount, secret, signatureKey string) bool {
	payload := orderID + statusCode + grossAmount + secret
	sum := sha512.Sum512([]byte(payload))
	expected := hex.EncodeToString(sum[:])
	return subtleConstantTimeEquals(expected, signatureKey)
}

func subtleConstantTimeEquals(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := 0; i < len(a); i++ {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
