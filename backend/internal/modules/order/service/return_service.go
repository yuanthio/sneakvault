package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

const refundCallTimeout = 15 * time.Second

const refundReconcileBatch = 50

const refundReconcileLockKey = "returns:refund:reconcile"

const refundReconcileLockTTL = 50 * time.Second

// RefundLocker grants a short exclusive lock for the periodic refund scan.
type RefundLocker interface {
	TryLock(ctx context.Context, key string, ttl time.Duration) (token string, acquired bool, err error)
	Unlock(ctx context.Context, key, token string) error
}

// RefundGateway executes Midtrans refunds and confirms them from transaction status.
type RefundGateway interface {
	RefundTransaction(ctx context.Context, req midtrans.RefundRequest) midtrans.RefundAttempt
	LookupRefundKey(ctx context.Context, orderID, refundKey string) (found bool, amount int64, err error)
}

// ReturnService owns return, exchange, and refund workflows.
type ReturnService struct {
	orders   repository.OrderRepository
	returns  repository.ReturnRepository
	variants catalogcontracts.VariantReader
	stock    catalogcontracts.StockReserver
	gateway  RefundGateway
	locker   RefundLocker
	tx       postgres.TransactionManager
	log      zerolog.Logger
	now      func() time.Time
}

// NewReturnService builds the return workflow service.
func NewReturnService(
	orders repository.OrderRepository,
	returns repository.ReturnRepository,
	variants catalogcontracts.VariantReader,
	stock catalogcontracts.StockReserver,
	gateway RefundGateway,
	tx postgres.TransactionManager,
	log zerolog.Logger,
) *ReturnService {
	return &ReturnService{
		orders:   orders,
		returns:  returns,
		variants: variants,
		stock:    stock,
		gateway:  gateway,
		tx:       tx,
		log:      log,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// SetLocker attaches the Redis lock used by the periodic refund scan.
func (s *ReturnService) SetLocker(locker RefundLocker) {
	s.locker = locker
}

// Create submits a member return or size exchange for a delivered order.
func (s *ReturnService) Create(ctx context.Context, userID uuid.UUID, orderNumber string, req dto.CreateReturnRequest) (*dto.ReturnResponse, error) {
	orderNumber = strings.TrimSpace(orderNumber)
	returnType, ok := entity.ParseReturnType(req.Type)
	if orderNumber == "" || !ok {
		return nil, apperrors.Validation("invalid return request")
	}
	reason := strings.TrimSpace(req.Reason)
	if n := utf8.RuneCountInString(reason); n < entity.ReturnReasonMinLength || n > entity.ReturnReasonMaxLength {
		return nil, apperrors.Validation("reason must be 10 to 500 characters")
	}
	if len(req.Items) == 0 {
		return nil, apperrors.Validation("return items are required")
	}

	var created *entity.ReturnRequest
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Lock the order so two requests cannot claim the same remaining quantity.
		order, err := s.orders.GetByOrderNumberForUpdate(txCtx, orderNumber)
		if err != nil {
			return err
		}
		if !order.BelongsTo(userID) {
			return apperrors.Forbidden("order does not belong to the authenticated member")
		}
		if order.Status != entity.StatusDelivered {
			return apperrors.Conflict("only delivered orders can be returned")
		}
		if !entity.ReturnWindowOpen(order.DeliveredAt, s.now()) {
			return apperrors.Conflict("return window has closed")
		}
		if len(req.Items) > len(order.Items) {
			return apperrors.Validation("too many return items")
		}

		orderItems := make(map[uuid.UUID]entity.OrderItem, len(order.Items))
		for _, item := range order.Items {
			orderItems[item.ID] = item
		}
		claimed, err := s.returns.ClaimedQuantities(txCtx, order.ID)
		if err != nil {
			return err
		}

		seen := make(map[uuid.UUID]struct{}, len(req.Items))
		items := make([]entity.ReturnRequestItem, 0, len(req.Items))
		for _, raw := range req.Items {
			itemID, err := uuid.Parse(strings.TrimSpace(raw.OrderItemID))
			if err != nil {
				return apperrors.Validation("invalid order_item_id")
			}
			if _, dup := seen[itemID]; dup {
				return apperrors.Validation("duplicate order_item_id")
			}
			seen[itemID] = struct{}{}
			orderItem, exists := orderItems[itemID]
			if !exists {
				return apperrors.Validation("order item does not belong to this order")
			}
			if raw.Quantity < 1 {
				return apperrors.Validation("quantity must be at least 1")
			}
			if claimed[itemID]+raw.Quantity > orderItem.Quantity {
				return apperrors.Conflict("return quantity exceeds the remaining quantity")
			}

			line := entity.ReturnRequestItem{
				OrderItemID:         itemID,
				Quantity:            raw.Quantity,
				ProductVariantID:    orderItem.ProductVariantID,
				ProductID:           orderItem.ProductID,
				ProductNameSnapshot: orderItem.ProductNameSnapshot,
				SizeSnapshot:        orderItem.SizeSnapshot,
				UnitPrice:           orderItem.UnitPrice,
				OrderQuantity:       orderItem.Quantity,
				OrderSubtotal:       orderItem.Subtotal,
			}
			exchangeRaw := strings.TrimSpace(raw.ExchangeVariantID)
			if returnType == entity.ReturnTypeReturn {
				if exchangeRaw != "" {
					return apperrors.Validation("exchange_variant_id is only valid for size exchange")
				}
			} else {
				exchangeID, err := uuid.Parse(exchangeRaw)
				if err != nil {
					return apperrors.Validation("exchange_variant_id is required for size exchange")
				}
				sellable, err := s.requireExchangeVariant(txCtx, orderItem, exchangeID, raw.Quantity)
				if err != nil {
					return err
				}
				line.ExchangeVariantID = &exchangeID
				line.ExchangeSizeSnapshot = sellable.Variant.Size
			}
			items = append(items, line)
		}

		request := &entity.ReturnRequest{
			OrderID:     order.ID,
			OrderNumber: order.OrderNumber,
			UserID:      userID,
			Type:        returnType,
			Reason:      reason,
			Status:      entity.ReturnPending,
			Items:       items,
		}
		if err := s.returns.Create(txCtx, request); err != nil {
			return err
		}
		created = request
		return nil
	})
	if err != nil {
		return nil, err
	}
	response := dto.ToReturnResponse(*created)
	return &response, nil
}

// ListMine returns the member's return requests for one owned order.
func (s *ReturnService) ListMine(ctx context.Context, userID uuid.UUID, orderNumber string) ([]dto.ReturnResponse, error) {
	order, err := s.orders.GetByOrderNumber(ctx, strings.TrimSpace(orderNumber))
	if err != nil {
		return nil, err
	}
	if !order.BelongsTo(userID) {
		return nil, apperrors.Forbidden("order does not belong to the authenticated member")
	}
	requests, err := s.returns.ListByOrderID(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	return mapReturns(requests), nil
}

// ListAdmin returns the admin return queue.
func (s *ReturnService) ListAdmin(ctx context.Context, status string, page, pageSize int) ([]dto.ReturnResponse, response.Meta, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != "" {
		if _, ok := entity.ParseReturnStatus(status); !ok {
			return nil, response.Meta{}, apperrors.Validation("invalid return status")
		}
	}
	pagination := response.NormalizePagination(page, pageSize)
	requests, total, err := s.returns.ListAdmin(ctx, status, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}
	return mapReturns(requests), response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

// Decide approves a pending request or rejects a pending or approved request.
func (s *ReturnService) Decide(ctx context.Context, adminID, returnID uuid.UUID, req dto.DecideReturnRequest) (*dto.ReturnResponse, error) {
	target, ok := entity.ParseReturnStatus(req.Status)
	if !ok || (target != entity.ReturnApproved && target != entity.ReturnRejected) {
		return nil, apperrors.Validation("status must be APPROVED or REJECTED")
	}
	note := strings.TrimSpace(req.AdminNote)
	if utf8.RuneCountInString(note) > entity.AdminNoteMaxLength {
		return nil, apperrors.Validation("admin_note must be 500 characters or fewer")
	}
	if target == entity.ReturnRejected && utf8.RuneCountInString(note) < entity.ReturnReasonMinLength {
		return nil, apperrors.Validation("admin_note must be 10 to 500 characters when rejecting")
	}

	var updated *entity.ReturnRequest
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.returns.GetByID(txCtx, returnID)
		if err != nil {
			return err
		}
		if _, err := s.orders.GetByOrderNumberForUpdate(txCtx, current.OrderNumber); err != nil {
			return err
		}
		request, err := s.returns.GetByIDForUpdate(txCtx, returnID)
		if err != nil {
			return err
		}
		switch {
		case request.Status == entity.ReturnPending && (target == entity.ReturnApproved || target == entity.ReturnRejected):
		case request.Status == entity.ReturnApproved && target == entity.ReturnRejected:
		default:
			return apperrors.Conflict("return request cannot move to that status")
		}
		if target == entity.ReturnApproved && request.Type == entity.ReturnTypeExchange {
			if err := s.recheckExchange(txCtx, request); err != nil {
				return err
			}
		}
		now := s.now()
		if err := s.returns.UpdateDecision(txCtx, request.ID, request.Status, target, note, adminID, now); err != nil {
			return err
		}
		request.Status = target
		request.AdminNote = note
		request.DecidedBy = &adminID
		request.DecidedAt = &now
		request.UpdatedAt = now
		updated = request
		return nil
	})
	if err != nil {
		return nil, err
	}
	response := dto.ToReturnResponse(*updated)
	return &response, nil
}

// Receive marks goods received, moves stock once, and creates the refund record.
func (s *ReturnService) Receive(ctx context.Context, adminID, returnID uuid.UUID, req dto.ReceiveReturnRequest) (*dto.ReturnResponse, error) {
	if len(req.Items) == 0 {
		return nil, apperrors.Validation("received items are required")
	}
	resellable := make(map[uuid.UUID]bool, len(req.Items))
	for _, item := range req.Items {
		id, err := uuid.Parse(strings.TrimSpace(item.ReturnItemID))
		if err != nil || item.IsResellable == nil {
			return nil, apperrors.Validation("each received item needs return_item_id and is_resellable")
		}
		if _, dup := resellable[id]; dup {
			return nil, apperrors.Validation("duplicate return_item_id")
		}
		resellable[id] = *item.IsResellable
	}

	var completed *entity.ReturnRequest
	var refundToRun *entity.Refund
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.returns.GetByID(txCtx, returnID)
		if err != nil {
			return err
		}
		order, err := s.orders.GetByOrderNumberForUpdate(txCtx, current.OrderNumber)
		if err != nil {
			return err
		}
		request, err := s.returns.GetByIDForUpdate(txCtx, returnID)
		if err != nil {
			return err
		}
		if request.Status == entity.ReturnCompleted {
			return apperrors.Conflict("return request was already received")
		}
		if request.Status != entity.ReturnApproved {
			return apperrors.Conflict("only approved returns can be received")
		}
		if len(resellable) != len(request.Items) {
			return apperrors.Validation("every return item must be marked resellable or not")
		}
		for _, item := range request.Items {
			if _, ok := resellable[item.ID]; !ok {
				return apperrors.Validation("every return item must be marked resellable or not")
			}
		}

		variantIDs := make([]uuid.UUID, 0, len(request.Items)*2)
		for _, item := range request.Items {
			variantIDs = append(variantIDs, item.ProductVariantID)
			if item.ExchangeVariantID != nil {
				variantIDs = append(variantIDs, *item.ExchangeVariantID)
			}
		}
		if err := s.returns.LockVariants(txCtx, variantIDs); err != nil {
			return err
		}
		if request.Type == entity.ReturnTypeExchange {
			if err := s.recheckExchange(txCtx, request); err != nil {
				return err
			}
		}

		nets, ok := entity.ItemNetValues(order.Items, order.ItemsSubtotal, order.DiscountAmount)
		if !ok {
			return apperrors.Internal("failed to allocate order discount", nil)
		}
		completedQty, err := s.returns.CompletedQuantities(txCtx, order.ID)
		if err != nil {
			return err
		}
		committed, err := s.returns.CommittedRefundTotal(txCtx, order.ID)
		if err != nil {
			return err
		}

		release := map[uuid.UUID]int{}
		reserve := map[uuid.UUID]int{}
		var refundTotal int64
		for i := range request.Items {
			item := &request.Items[i]
			sellable := resellable[item.ID]
			item.IsResellable = &sellable
			if sellable {
				release[item.ProductVariantID] += item.Quantity
			}
			if request.Type == entity.ReturnTypeExchange {
				if item.ExchangeVariantID == nil {
					return apperrors.Conflict("exchange variant is missing")
				}
				reserve[*item.ExchangeVariantID] += item.Quantity
				item.RefundAmount = 0
				continue
			}
			amount, ok := entity.IncrementalItemRefund(nets[item.OrderItemID], completedQty[item.OrderItemID], item.Quantity, item.OrderQuantity)
			if !ok {
				return apperrors.Internal("failed to calculate return refund", nil)
			}
			item.RefundAmount = amount
			next, ok := entity.AddMoney(refundTotal, amount)
			if !ok {
				return apperrors.Internal("refund amount overflow", nil)
			}
			refundTotal = next
		}
		capAmount := order.ItemsSubtotal - order.DiscountAmount
		nextCommitted, ok := entity.AddMoney(committed, refundTotal)
		if !ok || refundTotal < 0 || nextCommitted > capAmount {
			return apperrors.Conflict("refund total would exceed the order item value")
		}

		for variantID, qty := range reserve {
			if err := s.stock.ReserveStock(txCtx, variantID, qty); err != nil {
				return err
			}
		}
		for variantID, qty := range release {
			if err := s.stock.ReleaseStock(txCtx, variantID, qty); err != nil {
				return err
			}
		}

		now := s.now()
		if err := s.returns.CompleteItems(txCtx, request.ID, now, request.Items); err != nil {
			return err
		}
		request.Status = entity.ReturnCompleted
		request.ReceivedAt = &now
		request.UpdatedAt = now

		if request.Type == entity.ReturnTypeReturn && refundTotal > 0 {
			refund := &entity.Refund{
				ReturnRequestID: request.ID,
				OrderID:         order.ID,
				OrderNumber:     order.OrderNumber,
				Amount:          refundTotal,
			}
			if entity.MidtransRefundSupported(order.PaymentType) {
				issued := now
				refund.Method = entity.RefundMethodMidtrans
				refund.Status = entity.RefundProcessing
				refund.RefundKey = newRefundKey()
				refund.RefundKeyIssuedAt = &issued
			} else {
				refund.Method = entity.RefundMethodManual
				refund.Status = entity.RefundAwaitingManual
			}
			if err := s.returns.CreateRefund(txCtx, refund); err != nil {
				return err
			}
			request.Refund = refund
			if refund.Method == entity.RefundMethodMidtrans {
				clone := *refund
				refundToRun = &clone
			}
		}
		completed = request
		s.log.Info().
			Str("return_id", request.ID.String()).
			Str("admin_id", adminID.String()).
			Msg("return goods received")
		return nil
	})
	if err != nil {
		return nil, err
	}
	if refundToRun != nil {
		s.executeMidtransRefund(ctx, refundToRun.ReturnRequestID)
		refreshed, refreshErr := s.returns.GetByID(ctx, returnID)
		if refreshErr == nil {
			completed = refreshed
		}
	}
	response := dto.ToReturnResponse(*completed)
	return &response, nil
}

func (s *ReturnService) requireExchangeVariant(ctx context.Context, orderItem entity.OrderItem, exchangeID uuid.UUID, quantity int) (*catalogcontracts.SellableVariant, error) {
	if exchangeID == orderItem.ProductVariantID {
		return nil, apperrors.Validation("exchange size must be different from the purchased size")
	}
	sellable, err := s.variants.GetVariantSellable(ctx, exchangeID)
	if err != nil {
		return nil, err
	}
	if sellable.ProductID != orderItem.ProductID {
		return nil, apperrors.Validation("exchange size must belong to the same product")
	}
	if !sellable.IsPurchasable() {
		return nil, apperrors.Conflict("exchange product is not available")
	}
	if sellable.UnitPrice != orderItem.UnitPrice {
		return nil, apperrors.Conflict("exchange size price must match the purchased price")
	}
	if sellable.Variant.Stock < quantity {
		return nil, apperrors.Conflict("insufficient stock for exchange size")
	}
	return sellable, nil
}

func (s *ReturnService) recheckExchange(ctx context.Context, request *entity.ReturnRequest) error {
	needed := map[uuid.UUID]int{}
	for _, item := range request.Items {
		if item.ExchangeVariantID == nil {
			return apperrors.Conflict("exchange variant is missing")
		}
		orderItem := entity.OrderItem{
			ProductVariantID: item.ProductVariantID,
			ProductID:        item.ProductID,
			UnitPrice:        item.UnitPrice,
		}
		if _, err := s.requireExchangeVariant(ctx, orderItem, *item.ExchangeVariantID, item.Quantity); err != nil {
			return err
		}
		needed[*item.ExchangeVariantID] += item.Quantity
	}
	for variantID, qty := range needed {
		sellable, err := s.variants.GetVariantSellable(ctx, variantID)
		if err != nil {
			return err
		}
		if sellable.Variant.Stock < qty {
			return apperrors.Conflict("insufficient stock for exchange size")
		}
	}
	return nil
}

func mapReturns(requests []entity.ReturnRequest) []dto.ReturnResponse {
	out := make([]dto.ReturnResponse, 0, len(requests))
	for _, request := range requests {
		out = append(out, dto.ToReturnResponse(request))
	}
	return out
}

func newRefundKey() string {
	return "ret-" + uuid.NewString()
}
