package service

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// PaymentService exposes Midtrans Snap creation and webhook reconciliation.
type PaymentService struct {
	gateway  midtrans.PaymentGateway
	verifier midtrans.SignatureVerifier
	orders   orderrepo.OrderRepository
	stock    catalogcontracts.StockReserver
	tx       postgres.TransactionManager
	log      zerolog.Logger
}

func NewPaymentService(
	gateway midtrans.PaymentGateway,
	verifier midtrans.SignatureVerifier,
	orders orderrepo.OrderRepository,
	stock catalogcontracts.StockReserver,
	tx postgres.TransactionManager,
	log zerolog.Logger,
) *PaymentService {
	return &PaymentService{
		gateway:  gateway,
		verifier: verifier,
		orders:   orders,
		stock:    stock,
		tx:       tx,
		log:      log,
	}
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

// ExpireTransaction closes an unpaid Midtrans transaction before a local PENDING cancel.
func (s *PaymentService) ExpireTransaction(ctx context.Context, req midtrans.SnapRequest) error {
	if s.gateway == nil {
		return apperrors.Internal("payment gateway is not configured", nil)
	}
	if err := s.gateway.ExpireTransaction(ctx, req); err != nil {
		if errors.Is(err, midtrans.ErrTransactionAlreadyPaid) {
			return apperrors.Conflict("only pending orders can be cancelled")
		}
		return apperrors.Internal("failed to expire Midtrans transaction", err)
	}
	return nil
}

// HandleMidtransNotification verifies the signature and applies an idempotent status transition.
func (s *PaymentService) HandleMidtransNotification(ctx context.Context, note paymentdto.MidtransNotification) error {
	if s.verifier == nil {
		return apperrors.Internal("payment signature verifier is not configured", nil)
	}
	if !s.verifier.VerifySignature(note.OrderID, note.StatusCode, note.GrossAmount, note.SignatureKey) {
		s.log.Warn().Str("order_id", note.OrderID).Msg("midtrans webhook signature rejected")
		return apperrors.Unauthorized("invalid midtrans signature")
	}

	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		order, err := s.orders.GetByOrderNumberForUpdate(txCtx, note.OrderID)
		if err != nil {
			return err
		}

		if !grossAmountMatches(note.GrossAmount, order.TotalAmount) {
			s.log.Warn().
				Str("order_number", order.OrderNumber).
				Str("gross_amount", note.GrossAmount).
				Int64("total_amount", order.TotalAmount).
				Msg("midtrans webhook gross amount mismatch")
			return apperrors.Validation("gross amount does not match order total")
		}

		target, releaseStock, apply := mapMidtransStatus(note.TransactionStatus, note.FraudStatus)
		if !apply {
			s.log.Info().
				Str("order_number", order.OrderNumber).
				Str("transaction_status", note.TransactionStatus).
				Str("fraud_status", note.FraudStatus).
				Msg("midtrans webhook ignored (no status transition)")
			return nil
		}

		// Idempotent: already at the same terminal state (or paid) → no-op.
		if order.Status == target {
			return nil
		}
		// Fulfillment already started; never let Midtrans rewrite PROCESSING/SHIPPED/DELIVERED.
		if order.IsFulfillment() {
			s.log.Info().
				Str("order_number", order.OrderNumber).
				Str("current_status", string(order.Status)).
				Str("ignored_target", string(target)).
				Msg("midtrans webhook ignored for fulfillment order")
			return nil
		}
		// Never regress a paid order from later expire/cancel noise.
		if order.Status == entity.StatusPaid {
			s.log.Info().
				Str("order_number", order.OrderNumber).
				Str("ignored_target", string(target)).
				Msg("midtrans webhook ignored for already paid order")
			return nil
		}
		// Cancel/expire/fail already restored size stock. A late settlement must not
		// mark PAID unless that stock is reserved again; this flow does not re-reserve.
		if !order.HoldsReservedStock() {
			s.log.Warn().
				Str("order_number", order.OrderNumber).
				Str("current_status", string(order.Status)).
				Str("ignored_target", string(target)).
				Msg("midtrans webhook ignored because reserved stock was already released")
			return nil
		}

		if releaseStock {
			for _, item := range order.Items {
				if err := s.stock.ReleaseStock(txCtx, item.ProductVariantID, item.Quantity); err != nil {
					return err
				}
			}
			return s.orders.UpdatePaymentOutcome(txCtx, order.ID, target, note.PaymentType, nil)
		}

		paidAt := time.Now().UTC()
		return s.orders.UpdatePaymentOutcome(txCtx, order.ID, target, note.PaymentType, &paidAt)
	})
}

func mapMidtransStatus(transactionStatus, fraudStatus string) (entity.Status, bool, bool) {
	switch strings.ToLower(strings.TrimSpace(transactionStatus)) {
	case "settlement":
		return entity.StatusPaid, false, true
	case "capture":
		if strings.EqualFold(fraudStatus, "challenge") {
			return "", false, false
		}
		// accept or empty fraud_status → paid
		return entity.StatusPaid, false, true
	case "expire":
		return entity.StatusExpired, true, true
	case "cancel":
		return entity.StatusCancelled, true, true
	case "deny":
		return entity.StatusFailed, true, true
	default:
		return "", false, false
	}
}

func grossAmountMatches(grossAmount string, total int64) bool {
	cleaned := strings.TrimSpace(grossAmount)
	if cleaned == "" {
		return false
	}
	parsed, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return false
	}
	return math.Abs(parsed-float64(total)) < 0.01
}
