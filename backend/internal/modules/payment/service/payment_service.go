package service

import (
	"context"

	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// PaymentService exposes Midtrans Snap creation to the order module.
// Webhook reconciliation lands here in Phase 5.
type PaymentService struct {
	gateway midtrans.PaymentGateway
}

func NewPaymentService(gateway midtrans.PaymentGateway) *PaymentService {
	return &PaymentService{gateway: gateway}
}

// CreateSnapTransaction requests a Midtrans Snap token for a PENDING order.
func (s *PaymentService) CreateSnapTransaction(ctx context.Context, req midtrans.SnapRequest) (*midtrans.SnapResult, error) {
	if s.gateway == nil {
		return nil, apperrors.Internal("payment gateway is not configured", nil)
	}
	result, err := s.gateway.CreateSnapTransaction(ctx, req)
	if err != nil {
		return nil, apperrors.Internal("failed to create Midtrans Snap transaction", err)
	}
	if result == nil || result.Token == "" {
		return nil, apperrors.Internal("Midtrans returned an empty snap token", nil)
	}
	return result, nil
}
