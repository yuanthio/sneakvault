package midtrans

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"fmt"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

// SnapRequest carries the fields needed to open a Midtrans Snap checkout.
type SnapRequest struct {
	OrderID     string
	GrossAmount int64
	Customer    SnapCustomer
	Items       []SnapItem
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

// PaymentGateway is the Midtrans Snap contract used by the order module.
type PaymentGateway interface {
	CreateSnapTransaction(ctx context.Context, req SnapRequest) (*SnapResult, error)
}

// SignatureVerifier validates Midtrans webhook authenticity.
type SignatureVerifier interface {
	VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool
}

// Gateway adapts midtrans-go Snap APIs for sandbox/production.
type Gateway struct {
	client    snap.Client
	serverKey string
}

// New builds a Snap client from config (sandbox unless IsProduction is true).
func New(cfg config.MidtransConfig) *Gateway {
	env := midtrans.Sandbox
	if cfg.IsProduction {
		env = midtrans.Production
	}

	var client snap.Client
	client.New(cfg.ServerKey, env)

	return &Gateway{
		client:    client,
		serverKey: cfg.ServerKey,
	}
}

func (g *Gateway) CreateSnapTransaction(ctx context.Context, req SnapRequest) (*SnapResult, error) {
	_ = ctx // midtrans-go Snap request uses its own HTTP client; keep ctx for future timeouts.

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

	resp, err := g.client.CreateTransaction(snapReq)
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

// VerifySignature implements Midtrans SHA512(order_id + status_code + gross_amount + server_key).
func (g *Gateway) VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool {
	if orderID == "" || statusCode == "" || grossAmount == "" || signatureKey == "" {
		return false
	}
	payload := orderID + statusCode + grossAmount + g.serverKey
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
