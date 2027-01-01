package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	couponcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/contracts"
	notificationcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	ordercontracts "github.com/yuanthio/sneakvault/backend/internal/modules/order/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	orderrepo "github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

const notificationWriteTimeout = 3 * time.Second

const orderEmailTimeout = 12 * time.Second

// snapPaymentWindow is the default Midtrans Snap checkout lifetime when no charge expiry exists yet.
const snapPaymentWindow = 24 * time.Hour

const pendingReconcileBatch = 50

const pendingReconcileLockKey = "payment:reconcile:pending"

const pendingReconcileLockTTL = 50 * time.Second

// ReconcileLocker grants a short exclusive lock for the periodic payment scan.
type ReconcileLocker interface {
	TryLock(ctx context.Context, key string, ttl time.Duration) (token string, acquired bool, err error)
	Unlock(ctx context.Context, key, token string) error
}

// RefundNotificationHandler confirms refunds after a signed Midtrans refund webhook.
// Refund webhooks must not be applied as a new payment.
type RefundNotificationHandler interface {
	HandleRefundNotification(ctx context.Context, orderNumber, grossAmount string) error
}

// PaymentService exposes Midtrans Snap creation and webhook reconciliation.
type PaymentService struct {
	gateway     midtrans.PaymentGateway
	verifier    midtrans.SignatureVerifier
	orders      orderrepo.OrderRepository
	stock       catalogcontracts.StockReserver
	coupons     couponcontracts.CouponRestorer
	notifier    notificationcontracts.OrderStatusNotifier
	orderMailer ordercontracts.OrderStatusEmailer
	locker      ReconcileLocker
	refunds     RefundNotificationHandler
	tx          postgres.TransactionManager
	log         zerolog.Logger
	mailWG      sync.WaitGroup

	reconcileMu     sync.Mutex
	reconcileCursor orderrepo.PendingReconcileCursor
}

// SetNotifier attaches the in-app notification writer used after payment status commits.
func (s *PaymentService) SetNotifier(notifier notificationcontracts.OrderStatusNotifier) {
	s.notifier = notifier
}

// SetOrderMailer attaches the account email sender used after payment status commits.
func (s *PaymentService) SetOrderMailer(mailer ordercontracts.OrderStatusEmailer) {
	s.orderMailer = mailer
}

// WaitOrderMail blocks until in-flight order emails finish. Tests use it after a webhook.
func (s *PaymentService) WaitOrderMail() {
	s.mailWG.Wait()
}

// SetLocker attaches the Redis lock used by the periodic reconciliation job.
func (s *PaymentService) SetLocker(locker ReconcileLocker) {
	s.locker = locker
}

// SetRefundNotifications attaches the return workflow that confirms refund webhooks.
func (s *PaymentService) SetRefundNotifications(handler RefundNotificationHandler) {
	s.refunds = handler
}

// SetCoupons attaches coupon usage restoration for cancelled, expired, or failed orders.
func (s *PaymentService) SetCoupons(coupons couponcontracts.CouponRestorer) {
	s.coupons = coupons
}

// notifyOrderStatus records a member notification after the payment status is committed.
// A notification failure is logged and never fails the Midtrans webhook.
func (s *PaymentService) notifyOrderStatus(ctx context.Context, order *entity.Order) {
	if s.notifier == nil || order == nil {
		return
	}
	notifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), notificationWriteTimeout)
	defer cancel()
	err := s.notifier.NotifyOrderStatus(notifyCtx, notificationcontracts.OrderStatusChange{
		UserID:         order.UserID,
		OrderNumber:    order.OrderNumber,
		Status:         string(order.Status),
		TrackingNumber: order.TrackingNumber,
	})
	if err != nil {
		s.log.Error().
			Err(err).
			Str("order_number", order.OrderNumber).
			Str("status", string(order.Status)).
			Msg("failed to record order status notification")
	}
}

func (s *PaymentService) recordOrderEmailIntent(ctx context.Context, order *entity.Order) error {
	if s.orderMailer == nil || order == nil || !entity.IsOrderEmailStatus(order.Status) {
		return nil
	}
	return s.orderMailer.RecordOrderEmailIntent(ctx, order.ID, order.UserID, string(order.Status))
}

// notifyOrderEmail sends the account email after the payment status is committed.
// A mail failure is logged and never fails the Midtrans webhook.
func (s *PaymentService) notifyOrderEmail(ctx context.Context, order *entity.Order) {
	if s.orderMailer == nil || order == nil || !entity.IsOrderEmailStatus(order.Status) {
		return
	}
	if err := s.recordOrderEmailIntent(ctx, order); err != nil {
		s.log.Error().
			Err(err).
			Str("order_number", order.OrderNumber).
			Str("status", string(order.Status)).
			Msg("failed to record order status email")
	}
	change := ordercontracts.OrderStatusEmailChange{
		OrderNumber:    order.OrderNumber,
		Status:         string(order.Status),
		TrackingNumber: order.TrackingNumber,
	}
	s.mailWG.Add(1)
	go func() {
		defer s.mailWG.Done()
		mailCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), orderEmailTimeout)
		defer cancel()
		if err := s.orderMailer.NotifyOrderEmail(mailCtx, change); err != nil {
			s.log.Error().
				Err(err).
				Str("order_number", change.OrderNumber).
				Str("status", change.Status).
				Msg("failed to send order status email")
		}
	}()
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

	status := strings.ToLower(strings.TrimSpace(note.TransactionStatus))
	if status == "refund" || status == "partial_refund" {
		// Refund details are outside signature_key, so confirm them with a Midtrans status check.
		// Never treat this notification as a new payment or a stock change.
		if s.refunds == nil {
			s.log.Error().Str("order_id", note.OrderID).Msg("refund webhook received before refund handler was configured")
			return apperrors.Internal("refund handler is not configured", nil)
		}
		s.log.Info().Str("order_id", note.OrderID).Str("transaction_status", status).Msg("midtrans refund webhook accepted")
		return s.refunds.HandleRefundNotification(ctx, note.OrderID, note.GrossAmount)
	}

	return s.applyPaymentTransition(ctx, paymentTransition{
		orderNumber:       note.OrderID,
		transactionStatus: note.TransactionStatus,
		fraudStatus:       note.FraudStatus,
		paymentType:       note.PaymentType,
		grossAmount:       note.GrossAmount,
		requireGrossMatch: true,
		source:            "webhook",
	})
}

type paymentTransition struct {
	orderNumber       string
	transactionStatus string
	fraudStatus       string
	paymentType       string
	grossAmount       string
	requireGrossMatch bool
	source            string
}

// applyPaymentTransition applies one Midtrans status with the same idempotent rules for webhook and reconciliation.
func (s *PaymentService) applyPaymentTransition(ctx context.Context, change paymentTransition) error {
	var changed *entity.Order
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		order, err := s.orders.GetByOrderNumberForUpdate(txCtx, change.orderNumber)
		if err != nil {
			return err
		}

		if change.requireGrossMatch && !grossAmountMatches(change.grossAmount, order.TotalAmount) {
			s.log.Warn().
				Str("order_number", order.OrderNumber).
				Str("gross_amount", change.grossAmount).
				Int64("total_amount", order.TotalAmount).
				Str("source", change.source).
				Msg("midtrans gross amount mismatch")
			return apperrors.Validation("gross amount does not match order total")
		}

		target, releaseStock, apply := mapMidtransStatus(change.transactionStatus, change.fraudStatus)
		if !apply {
			s.log.Info().
				Str("order_number", order.OrderNumber).
				Str("transaction_status", change.transactionStatus).
				Str("fraud_status", change.fraudStatus).
				Str("source", change.source).
				Msg("midtrans status ignored (no status transition)")
			return nil
		}

		// Idempotent: already at the same state. Still notify so a notification
		// that failed after the first commit can be recorded on retry.
		if order.Status == target {
			if err := s.recordOrderEmailIntent(txCtx, order); err != nil {
				return err
			}
			changed = order
			return nil
		}
		// Fulfillment already started; never let Midtrans rewrite PROCESSING/SHIPPED/DELIVERED.
		if order.IsFulfillment() {
			s.log.Info().
				Str("order_number", order.OrderNumber).
				Str("current_status", string(order.Status)).
				Str("ignored_target", string(target)).
				Str("source", change.source).
				Msg("midtrans status ignored for fulfillment order")
			return nil
		}
		// Never regress a paid order from later expire/cancel noise.
		if order.Status == entity.StatusPaid {
			s.log.Info().
				Str("order_number", order.OrderNumber).
				Str("ignored_target", string(target)).
				Str("source", change.source).
				Msg("midtrans status ignored for already paid order")
			return nil
		}
		// Cancel/expire/fail already restored size stock. A late settlement must not
		// mark PAID unless that stock is reserved again; this flow does not re-reserve.
		if !order.HoldsReservedStock() {
			s.log.Warn().
				Str("order_number", order.OrderNumber).
				Str("current_status", string(order.Status)).
				Str("ignored_target", string(target)).
				Str("source", change.source).
				Msg("midtrans status ignored because reserved stock was already released")
			return nil
		}

		var paidAt *time.Time
		if releaseStock {
			for _, item := range order.Items {
				if err := s.stock.ReleaseStock(txCtx, item.ProductVariantID, item.Quantity); err != nil {
					return err
				}
			}
			if s.coupons != nil {
				if err := s.coupons.RestoreOrder(txCtx, order.ID); err != nil {
					return err
				}
			}
		} else {
			now := time.Now().UTC()
			paidAt = &now
		}
		if err := s.orders.UpdatePaymentOutcome(txCtx, order.ID, target, change.paymentType, paidAt); err != nil {
			return err
		}
		order.Status = target
		if err := s.recordOrderEmailIntent(txCtx, order); err != nil {
			return err
		}
		changed = order
		return nil
	})
	if err != nil {
		return err
	}
	s.notifyOrderStatus(ctx, changed)
	s.notifyOrderEmail(ctx, changed)
	return nil
}

// ReconcilePendingOrder aligns one PENDING order with the official Midtrans status.
func (s *PaymentService) ReconcilePendingOrder(ctx context.Context, orderNumber string) error {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return apperrors.Validation("order_number is required")
	}
	if s.gateway == nil {
		return apperrors.Internal("payment gateway is not configured", nil)
	}

	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return err
	}
	if order.Status != entity.StatusPending {
		return nil
	}

	status, err := s.lookupPaymentStatus(ctx, order)
	if err != nil {
		return err
	}
	if err := validateReconcileStatus(order.OrderNumber, status); err != nil {
		return err
	}

	now := time.Now().UTC()
	if status == nil || !status.Found {
		if now.Sub(order.CreatedAt) < snapPaymentWindow {
			return nil
		}
		return s.expireOverduePending(ctx, order)
	}
	if !grossAmountMatches(status.GrossAmount, order.TotalAmount) {
		s.log.Warn().
			Str("order_number", order.OrderNumber).
			Str("gross_amount", status.GrossAmount).
			Int64("total_amount", order.TotalAmount).
			Msg("midtrans reconciliation gross amount mismatch")
		if midtransLooksPaid(status.TransactionStatus, status.FraudStatus) {
			return nil
		}
		if paymentDeadlinePassed(status, order, now) {
			return s.expireOverduePending(ctx, order)
		}
		return nil
	}

	_, _, apply := mapMidtransStatus(status.TransactionStatus, status.FraudStatus)
	if apply {
		return s.applyPaymentTransition(ctx, paymentTransition{
			orderNumber:       order.OrderNumber,
			transactionStatus: status.TransactionStatus,
			fraudStatus:       status.FraudStatus,
			paymentType:       status.PaymentType,
			grossAmount:       status.GrossAmount,
			requireGrossMatch: true,
			source:            "reconciliation",
		})
	}
	if paymentDeadlinePassed(status, order, now) {
		return s.expireOverduePending(ctx, order)
	}
	return nil
}

// ReconcilePendingOrders checks a rotating batch of PENDING orders whose payment webhook may have been missed.
func (s *PaymentService) ReconcilePendingOrders(ctx context.Context) error {
	unlock, acquired, err := s.acquireReconcileLock(ctx)
	if err != nil {
		return err
	}
	if !acquired {
		return nil
	}
	defer unlock()

	cursor := s.currentReconcileCursor()
	pending, err := s.orders.ListPendingOrders(ctx, cursor, pendingReconcileBatch)
	if err != nil {
		return err
	}
	if len(pending) == 0 && cursor.Set {
		s.storeReconcileCursor(orderrepo.PendingReconcileCursor{})
		pending, err = s.orders.ListPendingOrders(ctx, orderrepo.PendingReconcileCursor{}, pendingReconcileBatch)
		if err != nil {
			return err
		}
	}

	for _, item := range pending {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.ReconcilePendingOrder(ctx, item.OrderNumber); err != nil {
			s.log.Error().
				Err(err).
				Str("order_number", item.OrderNumber).
				Msg("pending payment reconciliation failed")
		}
		s.storeReconcileCursor(orderrepo.PendingReconcileCursor{
			CreatedAt:   item.CreatedAt,
			OrderNumber: item.OrderNumber,
			Set:         true,
		})
	}
	if len(pending) < pendingReconcileBatch {
		s.storeReconcileCursor(orderrepo.PendingReconcileCursor{})
	}
	return nil
}

func (s *PaymentService) acquireReconcileLock(ctx context.Context) (func(), bool, error) {
	if s.locker == nil {
		return func() {}, true, nil
	}
	token, acquired, err := s.locker.TryLock(ctx, pendingReconcileLockKey, pendingReconcileLockTTL)
	if err != nil {
		return func() {}, false, err
	}
	if !acquired {
		return func() {}, false, nil
	}
	return func() {
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		if err := s.locker.Unlock(unlockCtx, pendingReconcileLockKey, token); err != nil {
			s.log.Error().Err(err).Msg("failed to release pending payment reconciliation lock")
		}
	}, true, nil
}

func (s *PaymentService) currentReconcileCursor() orderrepo.PendingReconcileCursor {
	s.reconcileMu.Lock()
	defer s.reconcileMu.Unlock()
	return s.reconcileCursor
}

func (s *PaymentService) storeReconcileCursor(cursor orderrepo.PendingReconcileCursor) {
	s.reconcileMu.Lock()
	defer s.reconcileMu.Unlock()
	s.reconcileCursor = cursor
}

func (s *PaymentService) expireOverduePending(ctx context.Context, order *entity.Order) error {
	err := s.gateway.ExpireTransaction(ctx, midtrans.SnapRequest{
		OrderID:     order.OrderNumber,
		GrossAmount: order.TotalAmount,
		SnapToken:   order.SnapToken,
	})
	if err != nil {
		if errors.Is(err, midtrans.ErrTransactionAlreadyPaid) {
			return s.applyPaidAfterExpireRace(ctx, order.OrderNumber)
		}
		return err
	}

	// Re-read Midtrans after expire so a crash between the two steps can recover from the official status.
	status, checkErr := s.lookupPaymentStatus(ctx, order)
	if checkErr != nil {
		s.log.Error().
			Err(checkErr).
			Str("order_number", order.OrderNumber).
			Msg("failed to re-check Midtrans after expire; applying local expire")
		return s.applyLocalExpire(ctx, order.OrderNumber)
	}
	if err := validateReconcileStatus(order.OrderNumber, status); err != nil {
		return err
	}
	if status != nil && status.Found {
		if midtransLooksPaid(status.TransactionStatus, status.FraudStatus) {
			if !grossAmountMatches(status.GrossAmount, order.TotalAmount) {
				s.log.Warn().
					Str("order_number", order.OrderNumber).
					Str("gross_amount", status.GrossAmount).
					Int64("total_amount", order.TotalAmount).
					Msg("midtrans reconciliation gross amount mismatch")
				return nil
			}
			return s.applyPaymentTransition(ctx, paymentTransition{
				orderNumber:       order.OrderNumber,
				transactionStatus: status.TransactionStatus,
				fraudStatus:       status.FraudStatus,
				paymentType:       status.PaymentType,
				grossAmount:       status.GrossAmount,
				requireGrossMatch: true,
				source:            "reconciliation",
			})
		}
		_, _, apply := mapMidtransStatus(status.TransactionStatus, status.FraudStatus)
		if apply {
			return s.applyPaymentTransition(ctx, paymentTransition{
				orderNumber:       order.OrderNumber,
				transactionStatus: status.TransactionStatus,
				fraudStatus:       status.FraudStatus,
				paymentType:       status.PaymentType,
				grossAmount:       status.GrossAmount,
				requireGrossMatch: false,
				source:            "reconciliation",
			})
		}
		if strings.EqualFold(strings.TrimSpace(status.TransactionStatus), "pending") {
			return fmt.Errorf("midtrans transaction still pending after expire")
		}
	}
	return s.applyLocalExpire(ctx, order.OrderNumber)
}

func (s *PaymentService) applyLocalExpire(ctx context.Context, orderNumber string) error {
	return s.applyPaymentTransition(ctx, paymentTransition{
		orderNumber:       orderNumber,
		transactionStatus: "expire",
		source:            "reconciliation",
	})
}

func (s *PaymentService) applyPaidAfterExpireRace(ctx context.Context, orderNumber string) error {
	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return err
	}
	status, err := s.lookupPaymentStatus(ctx, order)
	if err != nil {
		return err
	}
	if err := validateReconcileStatus(orderNumber, status); err != nil {
		return err
	}
	if status == nil || !status.Found {
		return midtrans.ErrTransactionAlreadyPaid
	}
	return s.applyPaymentTransition(ctx, paymentTransition{
		orderNumber:       orderNumber,
		transactionStatus: status.TransactionStatus,
		fraudStatus:       status.FraudStatus,
		paymentType:       status.PaymentType,
		grossAmount:       status.GrossAmount,
		requireGrossMatch: true,
		source:            "reconciliation",
	})
}

func (s *PaymentService) lookupPaymentStatus(ctx context.Context, order *entity.Order) (*midtrans.TransactionStatus, error) {
	status, err := s.gateway.CheckTransaction(ctx, order.OrderNumber)
	if err != nil {
		return nil, err
	}
	if status != nil && status.Found {
		return status, nil
	}
	if strings.TrimSpace(order.SnapToken) == "" {
		if status == nil {
			return &midtrans.TransactionStatus{Found: false, OrderID: order.OrderNumber}, nil
		}
		return status, nil
	}
	return s.gateway.CheckSnapTransaction(ctx, order.SnapToken, order.OrderNumber)
}

func validateReconcileStatus(orderNumber string, status *midtrans.TransactionStatus) error {
	if status == nil || !status.Found {
		return nil
	}
	if !strings.EqualFold(strings.TrimSpace(status.OrderID), orderNumber) {
		return fmt.Errorf("midtrans order id mismatch")
	}
	return nil
}

func midtransLooksPaid(transactionStatus, fraudStatus string) bool {
	target, _, apply := mapMidtransStatus(transactionStatus, fraudStatus)
	return apply && target == entity.StatusPaid
}

func paymentDeadlinePassed(status *midtrans.TransactionStatus, order *entity.Order, now time.Time) bool {
	if status != nil && status.HasExpiry {
		return !now.Before(status.ExpiryTime)
	}
	return now.Sub(order.CreatedAt) >= snapPaymentWindow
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
	case "deny", "failure":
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
