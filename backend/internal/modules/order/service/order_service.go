package service

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	couponcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/coupon/contracts"
	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	notificationcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/notification/contracts"
	ordercontracts "github.com/yuanthio/sneakvault/backend/internal/modules/order/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// AddressReader loads a shipping address owned by the checkout member.
type AddressReader interface {
	GetByIDAndUserID(ctx context.Context, addressID, userID uuid.UUID) (*memberentity.Address, error)
}

// UserReader loads member profile fields for Midtrans customer details.
type UserReader interface {
	FindByID(ctx context.Context, id uuid.UUID) (*memberentity.User, error)
}

// SnapPayment creates Midtrans Snap tokens, expires unpaid transactions, and reconciles PENDING payments.
type SnapPayment interface {
	CreateSnapTransaction(ctx context.Context, req midtrans.SnapRequest) (*midtrans.SnapResult, error)
	ExpireTransaction(ctx context.Context, req midtrans.SnapRequest) error
	ReconcilePendingOrder(ctx context.Context, orderNumber string) error
}

// ShippingRateReader resolves the store shipping fee for a destination city.
type ShippingRateReader interface {
	ResolveFee(ctx context.Context, city string) (int64, error)
}

const maxTrackingNumberLength = 64

const defaultLowStockThreshold = catalogcontracts.LowStockThreshold

const notificationWriteTimeout = 3 * time.Second

const orderEmailTimeout = 12 * time.Second

// OrderService orchestrates atomic checkout: lock stock, persist PENDING order, create Snap.
type OrderService struct {
	orders      repository.OrderRepository
	addresses   AddressReader
	users       UserReader
	variants    catalogcontracts.VariantReader
	stock       catalogcontracts.StockReserver
	inventory   catalogcontracts.InventoryReader
	payments    SnapPayment
	rates       ShippingRateReader
	coupons     couponcontracts.CheckoutCoupon
	notifier    notificationcontracts.OrderStatusNotifier
	orderMailer ordercontracts.OrderStatusEmailer
	tx          postgres.TransactionManager
	log         zerolog.Logger
	mailWG      sync.WaitGroup
	returns     repository.ReturnRepository
}

// SetReturns attaches return persistence used by the Phase 23 sales report.
func (s *OrderService) SetReturns(returns repository.ReturnRepository) {
	s.returns = returns
}

// SetNotifier attaches the in-app notification writer used after order status commits.
func (s *OrderService) SetNotifier(notifier notificationcontracts.OrderStatusNotifier) {
	s.notifier = notifier
}

// SetOrderMailer attaches the account email sender used after order status commits.
func (s *OrderService) SetOrderMailer(mailer ordercontracts.OrderStatusEmailer) {
	s.orderMailer = mailer
}

// WaitOrderMail blocks until in-flight order emails finish. Tests use it after a status change.
func (s *OrderService) WaitOrderMail() {
	s.mailWG.Wait()
}

// SetCoupons attaches the checkout coupon pricer and redemption store.
func (s *OrderService) SetCoupons(coupons couponcontracts.CheckoutCoupon) {
	s.coupons = coupons
}

// notifyOrderStatus records a member notification after the order status is committed.
// A notification failure is logged and never undoes the order change.
func (s *OrderService) notifyOrderStatus(ctx context.Context, order *entity.Order) {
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

// recoverOrderNotification recreates a missed notification when the member reads the order.
// PENDING is skipped because that status is not notifiable.
// Historical reads do not create a new order email; only an unsent delivery row is retried.
func (s *OrderService) recoverOrderNotification(ctx context.Context, order *entity.Order) {
	if order == nil || order.Status == entity.StatusPending {
		return
	}
	s.notifyOrderStatus(ctx, order)
}

func (s *OrderService) recordOrderEmailIntent(ctx context.Context, order *entity.Order) error {
	if s.orderMailer == nil || order == nil || !entity.IsOrderEmailStatus(order.Status) {
		return nil
	}
	return s.orderMailer.RecordOrderEmailIntent(ctx, order.ID, order.UserID, string(order.Status))
}

// notifyOrderEmail sends the account email after the order status is committed.
// PROCESSING is ignored. A mail failure is logged and never undoes the order change.
func (s *OrderService) notifyOrderEmail(ctx context.Context, order *entity.Order) {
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

// retryUnsentOrderEmail retries a recorded delivery that never started SMTP.
func (s *OrderService) retryUnsentOrderEmail(ctx context.Context, order *entity.Order) {
	if s.orderMailer == nil || order == nil || order.OrderNumber == "" {
		return
	}
	orderNumber := order.OrderNumber
	s.mailWG.Add(1)
	go func() {
		defer s.mailWG.Done()
		mailCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), orderEmailTimeout)
		defer cancel()
		if err := s.orderMailer.RetryUnsentOrderEmails(mailCtx, orderNumber); err != nil {
			s.log.Error().
				Err(err).
				Str("order_number", orderNumber).
				Msg("failed to retry order status email")
		}
	}()
}

func NewOrderService(
	orders repository.OrderRepository,
	addresses AddressReader,
	users UserReader,
	variants catalogcontracts.VariantReader,
	stock catalogcontracts.StockReserver,
	inventory catalogcontracts.InventoryReader,
	payments SnapPayment,
	rates ShippingRateReader,
	tx postgres.TransactionManager,
	log zerolog.Logger,
) *OrderService {
	return &OrderService{
		orders:    orders,
		addresses: addresses,
		users:     users,
		variants:  variants,
		stock:     stock,
		inventory: inventory,
		payments:  payments,
		rates:     rates,
		tx:        tx,
		log:       log,
	}
}

// List returns the authenticated member's orders newest-first.
func (s *OrderService) List(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]dto.OrderSummary, response.Meta, error) {
	pagination := response.NormalizePagination(page, pageSize)
	orders, total, err := s.orders.ListByUserID(ctx, userID, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}
	for i := range orders {
		if orders[i].Status == entity.StatusPending {
			if refreshed := s.reconcilePendingOrder(ctx, &orders[i]); refreshed != nil {
				orders[i] = *refreshed
			}
		}
		s.recoverOrderNotification(ctx, &orders[i])
	}
	return summarizeOrders(orders), response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

// ListAll returns a page of store orders for admin monitoring.
func (s *OrderService) ListAll(ctx context.Context, query dto.AdminOrderListQuery, page, pageSize int) ([]dto.OrderSummary, response.Meta, error) {
	filter, err := normalizeAdminOrderFilter(query)
	if err != nil {
		return nil, response.Meta{}, err
	}
	pagination := response.NormalizePagination(page, pageSize)
	orders, total, err := s.orders.ListAll(ctx, filter, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}
	return summarizeOrders(orders), response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

// GetAdmin returns one store order without member ownership checks.
func (s *OrderService) GetAdmin(ctx context.Context, orderNumber string) (*dto.OrderDetail, error) {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return nil, apperrors.Validation("order_number is required")
	}
	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return nil, err
	}
	if order.Status == entity.StatusPending {
		order = s.reconcilePendingOrder(ctx, order)
	}
	detail := dto.ToAdminOrderDetail(*order)
	return &detail, nil
}

// Dashboard returns product count, orders by status, and low-stock size variants.
func (s *OrderService) Dashboard(ctx context.Context) (*dto.AdminDashboard, error) {
	if s.inventory == nil {
		return nil, apperrors.Internal("catalog inventory reader is not configured", nil)
	}
	productCount, err := s.inventory.CountProducts(ctx)
	if err != nil {
		return nil, err
	}
	statusCounts, err := s.orders.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	lowStock, err := s.inventory.ListLowStockVariants(ctx, defaultLowStockThreshold)
	if err != nil {
		return nil, err
	}

	ordersByStatus := make(map[string]int64, len(entity.KnownStatuses()))
	for _, status := range entity.KnownStatuses() {
		ordersByStatus[string(status)] = statusCounts[status]
	}

	items := make([]dto.LowStockVariant, 0, len(lowStock))
	for _, row := range lowStock {
		items = append(items, dto.LowStockVariant{
			ProductID:   row.ProductID.String(),
			ProductName: row.ProductName,
			ProductSlug: row.ProductSlug,
			VariantID:   row.VariantID.String(),
			Size:        row.Size,
			SKU:         row.SKU,
			Stock:       row.Stock,
		})
	}

	return &dto.AdminDashboard{
		ProductCount:   productCount,
		OrdersByStatus: ordersByStatus,
		LowStock:       items,
	}, nil
}

func normalizeAdminOrderFilter(query dto.AdminOrderListQuery) (repository.AdminOrderFilter, error) {
	filter := repository.AdminOrderFilter{
		OrderNumber: strings.TrimSpace(query.OrderNumber),
	}
	status := strings.ToUpper(strings.TrimSpace(query.Status))
	if status == "" {
		return filter, nil
	}
	parsed, ok := entity.ParseStatus(status)
	if !ok {
		return repository.AdminOrderFilter{}, apperrors.Validation("invalid order status")
	}
	filter.Status = string(parsed)
	return filter, nil
}

func summarizeOrders(orders []entity.Order) []dto.OrderSummary {
	out := make([]dto.OrderSummary, 0, len(orders))
	for _, order := range orders {
		out = append(out, dto.ToOrderSummary(order))
	}
	return out
}

// Cancel lets the owning member cancel a PENDING order and restore reserved size stock.
func (s *OrderService) Cancel(ctx context.Context, userID uuid.UUID, orderNumber string) (*dto.OrderDetail, error) {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return nil, apperrors.Validation("order_number is required")
	}

	var cancelled *entity.Order
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		order, err := s.orders.GetByOrderNumberForUpdate(txCtx, orderNumber)
		if err != nil {
			return err
		}
		if !order.BelongsTo(userID) {
			return apperrors.Forbidden("order does not belong to the authenticated member")
		}
		if order.Status == entity.StatusCancelled {
			if err := s.recordOrderEmailIntent(txCtx, order); err != nil {
				return err
			}
			cancelled = order
			return nil
		}
		if order.Status != entity.StatusPending {
			return apperrors.Conflict("only pending orders can be cancelled")
		}
		if s.payments == nil {
			return apperrors.Internal("payment gateway is not configured", nil)
		}

		user, err := s.users.FindByID(txCtx, userID)
		if err != nil {
			return err
		}
		// Close Midtrans first so a later settlement cannot charge a cancelled order.
		if err := s.payments.ExpireTransaction(txCtx, snapRequestFromOrder(order, user)); err != nil {
			return err
		}

		for _, item := range order.Items {
			if err := s.stock.ReleaseStock(txCtx, item.ProductVariantID, item.Quantity); err != nil {
				return err
			}
		}
		if err := s.restoreCoupon(txCtx, order.ID); err != nil {
			return err
		}
		if err := s.orders.UpdateStatus(txCtx, order.ID, entity.StatusCancelled); err != nil {
			return err
		}
		order.Status = entity.StatusCancelled
		if err := s.recordOrderEmailIntent(txCtx, order); err != nil {
			return err
		}
		cancelled = order
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Also runs for an already-cancelled order so a missed notification can be recorded.
	s.notifyOrderStatus(ctx, cancelled)
	s.notifyOrderEmail(ctx, cancelled)
	s.log.Info().Str("order_number", cancelled.OrderNumber).Msg("pending order cancelled by member")
	detail := dto.ToOrderDetail(*cancelled)
	s.attachEmailConfirmation(ctx, cancelled, &detail)
	return &detail, nil
}

// UpdateFulfillment advances a paid order through PROCESSING, SHIPPED, then DELIVERED.
func (s *OrderService) UpdateFulfillment(ctx context.Context, orderNumber string, req dto.FulfillmentRequest) (*dto.OrderDetail, error) {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return nil, apperrors.Validation("order_number is required")
	}

	requested, ok := entity.ParseStatus(strings.ToUpper(strings.TrimSpace(req.Status)))
	if !ok {
		return nil, apperrors.Validation("invalid order status")
	}
	trackingNumber := strings.TrimSpace(req.TrackingNumber)
	if len([]rune(trackingNumber)) > maxTrackingNumberLength {
		return nil, apperrors.Validation("tracking_number must be 64 characters or fewer")
	}

	var updated *entity.Order
	alreadyApplied := false
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		order, err := s.orders.GetByOrderNumberForUpdate(txCtx, orderNumber)
		if err != nil {
			return err
		}

		// Repeating the current fulfillment status is a no-op that can recover a missed notification.
		if order.Status == requested && order.IsFulfillment() {
			if err := s.recordOrderEmailIntent(txCtx, order); err != nil {
				return err
			}
			updated = order
			alreadyApplied = true
			return nil
		}

		next, canAdvance := entity.NextFulfillmentStatus(order.Status)
		if !canAdvance || next != requested {
			return apperrors.Conflict("fulfillment status must advance sequentially")
		}

		persistTracking := order.TrackingNumber
		var shippedAt *time.Time
		var deliveredAt *time.Time
		if requested == entity.StatusShipped {
			if trackingNumber == "" {
				return apperrors.Validation("tracking_number is required when marking shipped")
			}
			persistTracking = trackingNumber
			now := time.Now().UTC()
			shippedAt = &now
		}
		if requested == entity.StatusDelivered {
			now := time.Now().UTC()
			deliveredAt = &now
		}

		if err := s.orders.UpdateFulfillment(txCtx, order.ID, requested, persistTracking, shippedAt, deliveredAt); err != nil {
			return err
		}
		order.Status = requested
		order.TrackingNumber = persistTracking
		if shippedAt != nil {
			order.ShippedAt = shippedAt
		}
		if deliveredAt != nil && order.DeliveredAt == nil {
			order.DeliveredAt = deliveredAt
		}
		if err := s.recordOrderEmailIntent(txCtx, order); err != nil {
			return err
		}
		updated = order
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.notifyOrderStatus(ctx, updated)
	s.notifyOrderEmail(ctx, updated)
	if alreadyApplied {
		s.log.Info().
			Str("order_number", updated.OrderNumber).
			Str("status", string(updated.Status)).
			Msg("admin repeated current fulfillment status")
	} else {
		s.log.Info().
			Str("order_number", updated.OrderNumber).
			Str("status", string(updated.Status)).
			Msg("admin advanced order fulfillment")
	}
	detail := dto.ToAdminOrderDetail(*updated)
	return &detail, nil
}

// Get returns one order owned by the member.
func (s *OrderService) Get(ctx context.Context, userID uuid.UUID, orderNumber string) (*dto.OrderDetail, error) {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return nil, apperrors.Validation("order_number is required")
	}
	order, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return nil, err
	}
	if !order.BelongsTo(userID) {
		return nil, apperrors.Forbidden("order does not belong to the authenticated member")
	}
	if order.Status == entity.StatusPending {
		order = s.reconcilePendingOrder(ctx, order)
	}
	s.recoverOrderNotification(ctx, order)
	s.retryUnsentOrderEmail(ctx, order)
	detail := dto.ToOrderDetail(*order)
	s.attachEmailConfirmation(ctx, order, &detail)
	return &detail, nil
}

// attachEmailConfirmation adds the owner-only send state. A lookup failure leaves the order readable.
func (s *OrderService) attachEmailConfirmation(ctx context.Context, order *entity.Order, detail *dto.OrderDetail) {
	if s.orderMailer == nil || order == nil || detail == nil {
		return
	}
	confirmation, err := s.orderMailer.DescribeOrderEmail(ctx, order.ID, string(order.Status))
	if err != nil {
		s.log.Error().
			Err(err).
			Str("order_number", order.OrderNumber).
			Msg("failed to read order email confirmation")
		return
	}
	if confirmation.State == "" {
		return
	}
	detail.EmailConfirmation = &dto.EmailConfirmation{State: confirmation.State}
}

// reconcilePendingOrder asks Midtrans for the official status of a PENDING order.
// A Midtrans failure is logged and the local order is still returned.
func (s *OrderService) reconcilePendingOrder(ctx context.Context, order *entity.Order) *entity.Order {
	if s.payments == nil || order == nil {
		return order
	}
	if err := s.payments.ReconcilePendingOrder(ctx, order.OrderNumber); err != nil {
		s.log.Error().
			Err(err).
			Str("order_number", order.OrderNumber).
			Msg("failed to reconcile pending payment")
		return order
	}
	refreshed, err := s.orders.GetByOrderNumber(ctx, order.OrderNumber)
	if err != nil {
		s.log.Error().
			Err(err).
			Str("order_number", order.OrderNumber).
			Msg("failed to reload order after payment reconciliation")
		return order
	}
	return refreshed
}

// Quote prices the cart and shipping without reserving stock or creating an order.
func (s *OrderService) Quote(ctx context.Context, userID uuid.UUID, req dto.CheckoutRequest) (*dto.CheckoutQuoteResponse, error) {
	merged, err := mergeCheckoutItems(req.Items)
	if err != nil {
		return nil, err
	}

	address, err := s.addresses.GetByIDAndUserID(ctx, req.AddressID, userID)
	if err != nil {
		return nil, err
	}

	lines, itemsSubtotal, err := s.priceCheckoutItems(ctx, merged, false)
	if err != nil {
		return nil, err
	}
	shippingFee, err := s.resolveShippingFee(ctx, address.City)
	if err != nil {
		return nil, err
	}
	discount, couponCode, err := s.quoteCoupon(ctx, userID, req.CouponCode, itemsSubtotal, shippingFee)
	if err != nil {
		return nil, err
	}
	total, err := chargeTotal(itemsSubtotal, discount, shippingFee)
	if err != nil {
		return nil, err
	}

	return &dto.CheckoutQuoteResponse{
		ItemsSubtotal:  itemsSubtotal,
		ShippingFee:    shippingFee,
		DiscountAmount: discount,
		CouponCode:     couponCode,
		TotalAmount:    total,
		City:           address.City,
		Items:          toCheckoutItems(lines),
	}, nil
}

// Checkout validates ownership, reserves size stock under row locks, and returns a Snap token.
func (s *OrderService) Checkout(ctx context.Context, userID uuid.UUID, req dto.CheckoutRequest) (*dto.CheckoutResponse, error) {
	merged, err := mergeCheckoutItems(req.Items)
	if err != nil {
		return nil, err
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var created *entity.Order

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		address, err := s.addresses.GetByIDAndUserID(txCtx, req.AddressID, userID)
		if err != nil {
			return err
		}

		shippingFee, err := s.resolveShippingFee(txCtx, address.City)
		if err != nil {
			return err
		}

		// Price first without locking stock so an invalid coupon cannot hold size inventory.
		_, previewSubtotal, err := s.priceCheckoutItems(txCtx, merged, false)
		if err != nil {
			return err
		}
		if _, _, err := s.quoteCoupon(txCtx, userID, req.CouponCode, previewSubtotal, shippingFee); err != nil {
			return err
		}

		lines, itemsSubtotal, err := s.priceCheckoutItems(txCtx, merged, true)
		if err != nil {
			return err
		}
		discount, couponCode, err := s.quoteCoupon(txCtx, userID, req.CouponCode, itemsSubtotal, shippingFee)
		if err != nil {
			return err
		}
		total, err := chargeTotal(itemsSubtotal, discount, shippingFee)
		if err != nil {
			return err
		}

		order := &entity.Order{
			OrderNumber: generateOrderNumber(),
			UserID:      userID,
			ShippingAddressSnapshot: entity.ShippingAddressSnapshot{
				RecipientName: address.RecipientName,
				Phone:         address.Phone,
				StreetAddress: address.StreetAddress,
				City:          address.City,
				PostalCode:    address.PostalCode,
			},
			ItemsSubtotal:  itemsSubtotal,
			ShippingFee:    shippingFee,
			DiscountAmount: discount,
			CouponCode:     couponCode,
			TotalAmount:    total,
			Status:         entity.StatusPending,
			Items:          lines,
		}
		if err := s.orders.Create(txCtx, order); err != nil {
			return err
		}
		if couponCode != "" {
			redeemedDiscount, redeemedCode, err := s.redeemCoupon(txCtx, userID, order.ID, couponCode, itemsSubtotal, shippingFee)
			if err != nil {
				return err
			}
			if redeemedDiscount != discount || redeemedCode != couponCode {
				return apperrors.Conflict("coupon changed during checkout")
			}
		}
		created = order
		return nil
	})
	if err != nil {
		return nil, err
	}

	snap, err := s.payments.CreateSnapTransaction(ctx, snapRequestFromOrder(created, user))
	if err != nil {
		s.log.Error().Err(err).Str("order_number", created.OrderNumber).Msg("midtrans snap create failed after stock reservation")
		if compErr := s.compensateFailedSnap(ctx, created); compErr != nil {
			s.log.Error().Err(compErr).Str("order_number", created.OrderNumber).Msg("failed to compensate stock after snap error")
		}
		return nil, err
	}

	if err := s.orders.UpdateSnapDetails(ctx, created.ID, snap.Token, snap.RedirectURL); err != nil {
		// Snap already charged Midtrans order_id; release stock so the member is not left with a stuck PENDING hold.
		s.log.Error().Err(err).Str("order_number", created.OrderNumber).Msg("failed to persist snap token")
		if compErr := s.compensateFailedSnap(ctx, created); compErr != nil {
			s.log.Error().Err(compErr).Str("order_number", created.OrderNumber).Msg("failed to compensate stock after snap persist error")
		}
		return nil, err
	}
	created.SnapToken = snap.Token
	created.SnapRedirectURL = snap.RedirectURL

	return toCheckoutResponse(created), nil
}

func (s *OrderService) compensateFailedSnap(ctx context.Context, order *entity.Order) error {
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		locked, err := s.orders.GetByOrderNumberForUpdate(txCtx, order.OrderNumber)
		if err != nil {
			return err
		}
		// A webhook may already have paid, expired, or failed this order.
		if locked.Status != entity.StatusPending {
			order.Status = locked.Status
			return nil
		}
		for _, item := range locked.Items {
			if err := s.stock.ReleaseStock(txCtx, item.ProductVariantID, item.Quantity); err != nil {
				return err
			}
		}
		if err := s.restoreCoupon(txCtx, locked.ID); err != nil {
			return err
		}
		if err := s.orders.UpdateStatus(txCtx, locked.ID, entity.StatusFailed); err != nil {
			return err
		}
		locked.Status = entity.StatusFailed
		if err := s.recordOrderEmailIntent(txCtx, locked); err != nil {
			return err
		}
		order.Status = entity.StatusFailed
		order.ID = locked.ID
		order.UserID = locked.UserID
		return nil
	})
	if err != nil {
		return err
	}
	if order.Status == entity.StatusFailed {
		s.notifyOrderStatus(ctx, order)
		s.notifyOrderEmail(ctx, order)
	}
	return nil
}

// reserveCheckoutStock takes row locks in a fixed order so concurrent checkouts cannot deadlock.
func (s *OrderService) reserveCheckoutStock(ctx context.Context, items []dto.CheckoutItemRequest) error {
	ordered := append([]dto.CheckoutItemRequest(nil), items...)
	sort.Slice(ordered, func(i, j int) bool {
		return bytes.Compare(ordered[i].ProductVariantID[:], ordered[j].ProductVariantID[:]) < 0
	})
	for _, item := range ordered {
		// FOR UPDATE, visibility recheck, and decrement happen inside ReserveStock.
		if err := s.stock.ReserveStock(ctx, item.ProductVariantID, item.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func (s *OrderService) priceCheckoutItems(ctx context.Context, items []dto.CheckoutItemRequest, reserve bool) ([]entity.OrderItem, int64, error) {
	// Reserving first means prices and visibility are read while the rows are locked.
	if reserve {
		if err := s.reserveCheckoutStock(ctx, items); err != nil {
			return nil, 0, err
		}
	}

	lines := make([]entity.OrderItem, 0, len(items))
	var itemsSubtotal int64

	for _, item := range items {
		sellable, err := s.variants.GetVariantSellable(ctx, item.ProductVariantID)
		if err != nil {
			return nil, 0, err
		}
		if !sellable.IsPurchasable() {
			return nil, 0, apperrors.Conflict("product is not available for purchase")
		}
		// Quote does not lock rows, but it must still reject quantities checkout cannot reserve.
		if !reserve && sellable.Variant.Stock < item.Quantity {
			return nil, 0, apperrors.Conflict("insufficient stock for selected size")
		}

		subtotal, ok := entity.CheckedLineSubtotal(sellable.UnitPrice, item.Quantity)
		if !ok {
			return nil, 0, apperrors.Internal("invalid unit price from catalog", nil)
		}

		nextSubtotal, ok := entity.AddMoney(itemsSubtotal, subtotal)
		if !ok {
			return nil, 0, apperrors.Internal("order subtotal overflow", nil)
		}
		itemsSubtotal = nextSubtotal
		lines = append(lines, entity.OrderItem{
			ProductVariantID:    item.ProductVariantID,
			ProductID:           sellable.ProductID,
			ProductSlug:         sellable.ProductSlug,
			ProductNameSnapshot: sellable.ProductName,
			SizeSnapshot:        sellable.Variant.Size,
			UnitPrice:           sellable.UnitPrice,
			Quantity:            item.Quantity,
			Subtotal:            subtotal,
		})
	}

	if itemsSubtotal <= 0 {
		return nil, 0, apperrors.Validation("order total must be greater than zero")
	}
	return lines, itemsSubtotal, nil
}

func (s *OrderService) resolveShippingFee(ctx context.Context, city string) (int64, error) {
	if s.rates == nil {
		return 0, apperrors.Internal("shipping rates are not configured", nil)
	}
	fee, err := s.rates.ResolveFee(ctx, city)
	if err != nil {
		return 0, err
	}
	if !entity.ValidateShippingFee(fee) {
		return 0, apperrors.Internal("invalid shipping fee from store rates", nil)
	}
	return fee, nil
}

func chargeTotal(itemsSubtotal, discountAmount, shippingFee int64) (int64, error) {
	total, ok := entity.OrderTotal(itemsSubtotal, discountAmount, shippingFee)
	if !ok {
		return 0, apperrors.Internal("order total overflow", nil)
	}
	if total <= 0 {
		return 0, apperrors.Validation("order total must be greater than zero")
	}
	return total, nil
}

func (s *OrderService) quoteCoupon(ctx context.Context, userID uuid.UUID, rawCode string, itemsSubtotal, shippingFee int64) (int64, string, error) {
	code := strings.TrimSpace(rawCode)
	if code == "" {
		return 0, "", nil
	}
	if s.coupons == nil {
		return 0, "", apperrors.Internal("coupon service is not configured", nil)
	}
	applied, err := s.coupons.Quote(ctx, userID, code, itemsSubtotal)
	if err != nil {
		return 0, "", err
	}
	discount, err := payableCouponDiscount(itemsSubtotal, applied.DiscountAmount, shippingFee)
	if err != nil {
		return 0, "", err
	}
	return discount, applied.Code, nil
}

func (s *OrderService) redeemCoupon(ctx context.Context, userID, orderID uuid.UUID, code string, itemsSubtotal, shippingFee int64) (int64, string, error) {
	if s.coupons == nil {
		return 0, "", apperrors.Internal("coupon service is not configured", nil)
	}
	result, err := s.coupons.Redeem(ctx, userID, orderID, code, itemsSubtotal)
	if err != nil {
		return 0, "", err
	}
	discount, err := payableCouponDiscount(itemsSubtotal, result.DiscountAmount, shippingFee)
	if err != nil {
		return 0, "", err
	}
	return discount, result.Code, nil
}

func payableCouponDiscount(itemsSubtotal, discountAmount, shippingFee int64) (int64, error) {
	capped := entity.CapDiscountForMinPayable(itemsSubtotal, discountAmount, shippingFee)
	if capped <= 0 {
		return 0, apperrors.Validation("coupon cannot be applied")
	}
	return capped, nil
}

func (s *OrderService) restoreCoupon(ctx context.Context, orderID uuid.UUID) error {
	if s.coupons == nil {
		return nil
	}
	return s.coupons.RestoreOrder(ctx, orderID)
}

func mergeCheckoutItems(items []dto.CheckoutItemRequest) ([]dto.CheckoutItemRequest, error) {
	if len(items) == 0 {
		return nil, apperrors.Validation("checkout items are required")
	}

	merged := make(map[uuid.UUID]int, len(items))
	orderKeys := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		if item.ProductVariantID == uuid.Nil {
			return nil, apperrors.Validation("product_variant_id is required")
		}
		if item.Quantity < 1 {
			return nil, apperrors.Validation("quantity must be at least 1")
		}
		if _, exists := merged[item.ProductVariantID]; !exists {
			orderKeys = append(orderKeys, item.ProductVariantID)
		}
		// Stock is a 32-bit column, so larger totals can never be fulfilled and may overflow.
		if item.Quantity > math.MaxInt32-merged[item.ProductVariantID] {
			return nil, apperrors.Validation("quantity is too large")
		}
		merged[item.ProductVariantID] += item.Quantity
	}

	out := make([]dto.CheckoutItemRequest, 0, len(orderKeys))
	for _, id := range orderKeys {
		out = append(out, dto.CheckoutItemRequest{
			ProductVariantID: id,
			Quantity:         merged[id],
		})
	}
	return out, nil
}

func generateOrderNumber() string {
	return fmt.Sprintf("SV-%s-%s", time.Now().UTC().Format("20060102150405"), strings.ToUpper(uuid.New().String()[:8]))
}

func snapRequestFromOrder(order *entity.Order, user *memberentity.User) midtrans.SnapRequest {
	items := make([]midtrans.SnapItem, 0, len(order.Items)+1)
	for _, item := range order.Items {
		items = append(items, midtrans.SnapItem{
			ID:       item.ProductVariantID.String(),
			Name:     truncateSnapName(fmt.Sprintf("%s EU %s", item.ProductNameSnapshot, item.SizeSnapshot)),
			Price:    item.UnitPrice,
			Quantity: int32(item.Quantity),
		})
	}
	// Midtrans requires item prices to sum to gross_amount, so shipping is a separate line.
	if order.ShippingFee > 0 {
		items = append(items, midtrans.SnapItem{
			ID:       "shipping",
			Name:     "Shipping",
			Price:    order.ShippingFee,
			Quantity: 1,
		})
	}
	if order.DiscountAmount > 0 {
		name := "Coupon"
		if order.CouponCode != "" {
			name = truncateSnapName("Coupon " + order.CouponCode)
		}
		items = append(items, midtrans.SnapItem{
			ID:       "discount",
			Name:     name,
			Price:    -order.DiscountAmount,
			Quantity: 1,
		})
	}
	customer := midtrans.SnapCustomer{Phone: order.ShippingAddressSnapshot.Phone}
	if user != nil {
		customer.FirstName = user.Name
		customer.Email = user.Email
	}
	return midtrans.SnapRequest{
		OrderID:     order.OrderNumber,
		GrossAmount: order.TotalAmount,
		Customer:    customer,
		Items:       items,
		SnapToken:   order.SnapToken,
	}
}

func truncateSnapName(name string) string {
	const maxLen = 50
	name = strings.TrimSpace(name)
	if len(name) <= maxLen {
		return name
	}
	return name[:maxLen]
}

func toCheckoutItems(lines []entity.OrderItem) []dto.CheckoutItemResponse {
	items := make([]dto.CheckoutItemResponse, 0, len(lines))
	for _, item := range lines {
		items = append(items, dto.CheckoutItemResponse{
			ID:                  item.ID,
			ProductVariantID:    item.ProductVariantID,
			ProductID:           item.ProductID,
			ProductSlug:         item.ProductSlug,
			ProductNameSnapshot: item.ProductNameSnapshot,
			SizeSnapshot:        item.SizeSnapshot,
			UnitPrice:           item.UnitPrice,
			Quantity:            item.Quantity,
			Subtotal:            item.Subtotal,
		})
	}
	return items
}

func toCheckoutResponse(order *entity.Order) *dto.CheckoutResponse {
	return &dto.CheckoutResponse{
		OrderNumber:     order.OrderNumber,
		Status:          string(order.Status),
		ItemsSubtotal:   order.ItemsSubtotal,
		ShippingFee:     order.ShippingFee,
		DiscountAmount:  order.DiscountAmount,
		CouponCode:      order.CouponCode,
		TotalAmount:     order.TotalAmount,
		SnapToken:       order.SnapToken,
		SnapRedirectURL: order.SnapRedirectURL,
		Items:           toCheckoutItems(order.Items),
	}
}
