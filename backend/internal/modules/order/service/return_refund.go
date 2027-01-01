package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// RetryRefund retries a Midtrans refund that failed for a definite reason.
// A new refund_key is created only after Midtrans status confirms the previous key was not accepted.
func (s *ReturnService) RetryRefund(ctx context.Context, adminID, returnID uuid.UUID) (*dto.ReturnResponse, error) {
	refund, err := s.returns.GetRefundByReturnID(ctx, returnID)
	if err != nil {
		return nil, err
	}
	if refund.Method != entity.RefundMethodMidtrans || refund.Status != entity.RefundFailed {
		return nil, apperrors.Conflict("only a failed Midtrans refund can be retried")
	}
	confirmed, err := s.confirmAcceptedRefund(ctx, refund)
	if err != nil {
		return nil, err
	}
	if confirmed {
		return s.loadReturnResponse(ctx, returnID)
	}

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.lockReturn(txCtx, returnID); err != nil {
			return err
		}
		current, err := s.returns.GetRefundByReturnIDForUpdate(txCtx, returnID)
		if err != nil {
			return err
		}
		if current.Method != entity.RefundMethodMidtrans || current.Status != entity.RefundFailed {
			return apperrors.Conflict("only a failed Midtrans refund can be retried")
		}
		if current.RefundKey != refund.RefundKey {
			return apperrors.Conflict("refund key changed")
		}
		now := s.now()
		if !entity.RefundKeyReusable(current.RefundKeyIssuedAt, now) {
			current.RefundKey = newRefundKey()
			current.RefundKeyIssuedAt = &now
		}
		current.Status = entity.RefundProcessing
		current.FailureReason = ""
		current.ProcessedBy = &adminID
		return s.returns.SaveRefund(txCtx, current)
	})
	if err != nil {
		return nil, err
	}
	s.executeMidtransRefund(ctx, returnID)
	return s.loadReturnResponse(ctx, returnID)
}

// ManualRefund switches a failed Midtrans refund to manual, or completes a manual refund.
func (s *ReturnService) ManualRefund(ctx context.Context, adminID, returnID uuid.UUID, req dto.ManualRefundRequest) (*dto.ReturnResponse, error) {
	reference := strings.TrimSpace(req.ManualReference)
	if utf8.RuneCountInString(reference) > entity.ManualReferenceMax || strings.ContainsAny(reference, "\r\n") {
		return nil, apperrors.Validation("manual_reference must be 64 characters or fewer")
	}

	current, err := s.returns.GetRefundByReturnID(ctx, returnID)
	if err != nil {
		return nil, err
	}
	if current.Status == entity.RefundFailed && current.Method == entity.RefundMethodMidtrans && reference == "" {
		confirmed, err := s.confirmAcceptedRefund(ctx, current)
		if err != nil {
			return nil, err
		}
		if confirmed {
			return s.loadReturnResponse(ctx, returnID)
		}
	}

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.lockReturn(txCtx, returnID); err != nil {
			return err
		}
		refund, err := s.returns.GetRefundByReturnIDForUpdate(txCtx, returnID)
		if err != nil {
			return err
		}
		now := s.now()
		switch {
		case refund.Status == entity.RefundFailed && refund.Method == entity.RefundMethodMidtrans && reference == "":
			refund.Method = entity.RefundMethodManual
			refund.Status = entity.RefundAwaitingManual
			refund.ProcessedBy = &adminID
			return s.returns.SaveRefund(txCtx, refund)
		case refund.Status == entity.RefundAwaitingManual && refund.Method == entity.RefundMethodManual:
			if reference == "" {
				return apperrors.Validation("manual_reference is required")
			}
			refund.Status = entity.RefundSucceeded
			refund.ManualReference = reference
			refund.ProcessedBy = &adminID
			refund.RefundedAt = &now
			refund.FailureReason = ""
			return s.returns.SaveRefund(txCtx, refund)
		case refund.Status == entity.RefundProcessing:
			return apperrors.Conflict("an uncertain Midtrans refund cannot be switched to manual")
		default:
			return apperrors.Conflict("refund cannot be updated manually")
		}
	})
	if err != nil {
		return nil, err
	}
	return s.loadReturnResponse(ctx, returnID)
}

// HandleRefundNotification checks Midtrans status after a refund webhook.
// It never changes order status or stock. Refund details are not covered by signature_key.
func (s *ReturnService) HandleRefundNotification(ctx context.Context, orderNumber, grossAmount string) error {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return apperrors.Validation("order_id is required")
	}
	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return err
	}
	amount, ok := midtrans.ParseIDRAmount(grossAmount)
	if !ok || amount != order.TotalAmount {
		return apperrors.Validation("gross amount does not match order total")
	}
	refunds, err := s.returns.ListRefundsByOrderID(ctx, order.ID)
	if err != nil {
		return err
	}
	for _, refund := range refunds {
		if refund.Method != entity.RefundMethodMidtrans || refund.Status != entity.RefundProcessing {
			continue
		}
		if err := s.confirmRefundFromStatus(ctx, refund.ReturnRequestID); err != nil {
			return err
		}
	}
	return nil
}

// ReconcileProcessingRefunds confirms uncertain Midtrans refunds and retries only after status says the key is absent.
func (s *ReturnService) ReconcileProcessingRefunds(ctx context.Context) error {
	unlock, acquired, err := s.acquireRefundLock(ctx)
	if err != nil {
		return err
	}
	if !acquired {
		return nil
	}
	defer unlock()

	refunds, err := s.returns.ListProcessingRefunds(ctx, refundReconcileBatch)
	if err != nil {
		return err
	}
	for _, refund := range refunds {
		if err := ctx.Err(); err != nil {
			return err
		}
		s.executeMidtransRefund(ctx, refund.ReturnRequestID)
	}
	return nil
}

func (s *ReturnService) executeMidtransRefund(ctx context.Context, returnID uuid.UUID) {
	if s.gateway == nil {
		s.log.Error().Str("return_id", returnID.String()).Msg("refund gateway is not configured")
		return
	}
	callCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), refundCallTimeout)
	defer cancel()

	refund, err := s.returns.GetRefundByReturnID(callCtx, returnID)
	if err != nil {
		s.log.Error().Err(err).Str("return_id", returnID.String()).Msg("failed to load refund")
		return
	}
	if refund.Method != entity.RefundMethodMidtrans || refund.Status != entity.RefundProcessing || refund.RefundKey == "" {
		return
	}

	found, amount, lookupErr := s.gateway.LookupRefundKey(callCtx, refund.OrderNumber, refund.RefundKey)
	if lookupErr != nil {
		s.log.Error().Err(lookupErr).Str("return_id", returnID.String()).Msg("midtrans refund status check failed")
		return
	}
	if found {
		s.finishRefundLookup(callCtx, returnID, amount)
		return
	}

	// An uncertain refund stays on the same key. A new key is allowed only after a definite failure.
	if !entity.RefundKeyReusable(refund.RefundKeyIssuedAt, s.now()) {
		s.log.Error().
			Str("return_id", returnID.String()).
			Msg("midtrans refund key expired while result is still unconfirmed")
		return
	}

	attempt := s.gateway.RefundTransaction(callCtx, midtrans.RefundRequest{
		OrderID:   refund.OrderNumber,
		RefundKey: refund.RefundKey,
		Amount:    refund.Amount,
		Reason:    "sneakvault return",
	})
	switch attempt.Kind {
	case midtrans.RefundAttemptSucceeded:
		if attempt.Amount != refund.Amount {
			s.log.Error().Str("return_id", returnID.String()).Msg("midtrans refund amount mismatch")
			return
		}
		s.markRefundSucceeded(callCtx, returnID)
	case midtrans.RefundAttemptFailed:
		// A definite rejection, including a reused key that Midtrans answers with 412,
		// is failed only after status confirms the key was not accepted.
		found, amount, lookupErr = s.gateway.LookupRefundKey(callCtx, refund.OrderNumber, refund.RefundKey)
		if lookupErr != nil {
			s.log.Error().Err(lookupErr).Str("return_id", returnID.String()).Msg("midtrans refund status check failed")
			return
		}
		if found {
			s.finishRefundLookup(callCtx, returnID, amount)
			return
		}
		s.markRefundFailed(callCtx, returnID, attempt.FailureReason)
	default:
		// Duplicate or uncertain responses are confirmed from the refund list, never assumed failed.
		found, amount, lookupErr = s.gateway.LookupRefundKey(callCtx, refund.OrderNumber, refund.RefundKey)
		if lookupErr != nil {
			s.log.Error().Err(lookupErr).Str("return_id", returnID.String()).Msg("midtrans refund status check failed")
			return
		}
		if found {
			s.finishRefundLookup(callCtx, returnID, amount)
		}
	}
}

func (s *ReturnService) confirmRefundFromStatus(ctx context.Context, returnID uuid.UUID) error {
	refund, err := s.returns.GetRefundByReturnID(ctx, returnID)
	if err != nil {
		return err
	}
	if refund.Status != entity.RefundProcessing || refund.RefundKey == "" || s.gateway == nil {
		return nil
	}
	found, amount, err := s.gateway.LookupRefundKey(ctx, refund.OrderNumber, refund.RefundKey)
	if err != nil {
		return apperrors.Internal("failed to confirm midtrans refund", err)
	}
	if !found {
		return nil
	}
	if amount != refund.Amount {
		s.log.Error().Str("return_id", returnID.String()).Msg("midtrans refund amount mismatch")
		return nil
	}
	s.markRefundSucceeded(ctx, returnID)
	return nil
}

// confirmAcceptedRefund marks a Midtrans refund succeeded when status already lists its key.
// A failed status read is an error, so retry and manual switch cannot treat the key as unused.
func (s *ReturnService) confirmAcceptedRefund(ctx context.Context, refund *entity.Refund) (bool, error) {
	if s.gateway == nil {
		return false, apperrors.Internal("refund gateway is not configured", nil)
	}
	if refund == nil || refund.RefundKey == "" {
		return false, apperrors.Conflict("refund key is missing")
	}
	found, amount, err := s.gateway.LookupRefundKey(ctx, refund.OrderNumber, refund.RefundKey)
	if err != nil {
		return false, apperrors.Internal("failed to confirm midtrans refund", err)
	}
	if !found {
		return false, nil
	}
	if amount != refund.Amount {
		return false, apperrors.Conflict("midtrans refund amount does not match")
	}
	if err := s.persistRefundSucceeded(ctx, refund.ReturnRequestID); err != nil {
		return false, err
	}
	return true, nil
}

func (s *ReturnService) finishRefundLookup(ctx context.Context, returnID uuid.UUID, amount int64) {
	refund, err := s.returns.GetRefundByReturnID(ctx, returnID)
	if err != nil {
		return
	}
	if amount != refund.Amount {
		s.log.Error().Str("return_id", returnID.String()).Msg("midtrans refund amount mismatch")
		return
	}
	s.markRefundSucceeded(ctx, returnID)
}

func (s *ReturnService) markRefundSucceeded(ctx context.Context, returnID uuid.UUID) {
	if err := s.persistRefundSucceeded(ctx, returnID); err != nil {
		s.log.Error().Err(err).Str("return_id", returnID.String()).Msg("failed to mark refund succeeded")
	}
}

func (s *ReturnService) persistRefundSucceeded(ctx context.Context, returnID uuid.UUID) error {
	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		refund, err := s.returns.GetRefundByReturnIDForUpdate(txCtx, returnID)
		if err != nil {
			return err
		}
		if refund.Status == entity.RefundSucceeded {
			return nil
		}
		if refund.Method != entity.RefundMethodMidtrans {
			return nil
		}
		// FAILED can still be corrected when status later proves the same key was accepted.
		if refund.Status != entity.RefundProcessing && refund.Status != entity.RefundFailed {
			return nil
		}
		now := s.now()
		refund.Status = entity.RefundSucceeded
		refund.RefundedAt = &now
		refund.FailureReason = ""
		return s.returns.SaveRefund(txCtx, refund)
	})
}

func (s *ReturnService) markRefundFailed(ctx context.Context, returnID uuid.UUID, reason string) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "midtrans rejected the refund"
	}
	if utf8.RuneCountInString(reason) > 255 {
		reason = string([]rune(reason)[:255])
	}
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		refund, err := s.returns.GetRefundByReturnIDForUpdate(txCtx, returnID)
		if err != nil {
			return err
		}
		if refund.Status != entity.RefundProcessing {
			return nil
		}
		refund.Status = entity.RefundFailed
		refund.FailureReason = reason
		return s.returns.SaveRefund(txCtx, refund)
	})
	if err != nil {
		s.log.Error().Err(err).Str("return_id", returnID.String()).Msg("failed to mark refund failed")
	}
}

func (s *ReturnService) lockReturn(ctx context.Context, returnID uuid.UUID) (*entity.ReturnRequest, error) {
	current, err := s.returns.GetByID(ctx, returnID)
	if err != nil {
		return nil, err
	}
	if _, err := s.orders.GetByOrderNumberForUpdate(ctx, current.OrderNumber); err != nil {
		return nil, err
	}
	return s.returns.GetByIDForUpdate(ctx, returnID)
}

func (s *ReturnService) loadReturnResponse(ctx context.Context, returnID uuid.UUID) (*dto.ReturnResponse, error) {
	request, err := s.returns.GetByID(ctx, returnID)
	if err != nil {
		return nil, err
	}
	response := dto.ToReturnResponse(*request)
	return &response, nil
}

func (s *ReturnService) acquireRefundLock(ctx context.Context) (func(), bool, error) {
	if s.locker == nil {
		return func() {}, true, nil
	}
	token, acquired, err := s.locker.TryLock(ctx, refundReconcileLockKey, refundReconcileLockTTL)
	if err != nil {
		return nil, false, err
	}
	if !acquired {
		return func() {}, false, nil
	}
	return func() {
		_ = s.locker.Unlock(context.WithoutCancel(ctx), refundReconcileLockKey, token)
	}, true, nil
}
