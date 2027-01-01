package service

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryReturnRepo struct {
	requests map[uuid.UUID]*entity.ReturnRequest
	refunds  map[uuid.UUID]*entity.Refund
}

func newMemoryReturnRepo() *memoryReturnRepo {
	return &memoryReturnRepo{
		requests: make(map[uuid.UUID]*entity.ReturnRequest),
		refunds:  make(map[uuid.UUID]*entity.Refund),
	}
}

func (r *memoryReturnRepo) Create(_ context.Context, request *entity.ReturnRequest) error {
	if request.ID == uuid.Nil {
		request.ID = uuid.New()
	}
	now := time.Now().UTC()
	request.CreatedAt = now
	request.UpdatedAt = now
	clone := cloneReturn(request)
	for i := range clone.Items {
		if clone.Items[i].ID == uuid.Nil {
			clone.Items[i].ID = uuid.New()
		}
		clone.Items[i].ReturnRequestID = clone.ID
		request.Items[i].ID = clone.Items[i].ID
		request.Items[i].ReturnRequestID = clone.ID
	}
	r.requests[clone.ID] = clone
	return nil
}

func (r *memoryReturnRepo) GetByID(_ context.Context, id uuid.UUID) (*entity.ReturnRequest, error) {
	request, ok := r.requests[id]
	if !ok {
		return nil, apperrors.NotFound("return request not found")
	}
	clone := cloneReturn(request)
	if refund, ok := r.refunds[id]; ok {
		copied := *refund
		clone.Refund = &copied
	}
	return clone, nil
}

func (r *memoryReturnRepo) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.ReturnRequest, error) {
	return r.GetByID(ctx, id)
}

func (r *memoryReturnRepo) ListByOrderID(_ context.Context, orderID uuid.UUID) ([]entity.ReturnRequest, error) {
	out := make([]entity.ReturnRequest, 0)
	for _, request := range r.requests {
		if request.OrderID != orderID {
			continue
		}
		clone := cloneReturn(request)
		if refund, ok := r.refunds[request.ID]; ok {
			copied := *refund
			clone.Refund = &copied
		}
		out = append(out, *clone)
	}
	return out, nil
}

func (r *memoryReturnRepo) ListAdmin(_ context.Context, status string, limit, offset int) ([]entity.ReturnRequest, int64, error) {
	matched := make([]entity.ReturnRequest, 0)
	for _, request := range r.requests {
		if status != "" && string(request.Status) != status {
			continue
		}
		clone := cloneReturn(request)
		matched = append(matched, *clone)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	total := int64(len(matched))
	if offset > len(matched) {
		return []entity.ReturnRequest{}, total, nil
	}
	matched = matched[offset:]
	if limit > 0 && len(matched) > limit {
		matched = matched[:limit]
	}
	return matched, total, nil
}

func (r *memoryReturnRepo) ClaimedQuantities(_ context.Context, orderID uuid.UUID) (map[uuid.UUID]int, error) {
	return r.sumQty(orderID, true), nil
}

func (r *memoryReturnRepo) CompletedQuantities(_ context.Context, orderID uuid.UUID) (map[uuid.UUID]int, error) {
	return r.sumQty(orderID, false), nil
}

func (r *memoryReturnRepo) sumQty(orderID uuid.UUID, claimed bool) map[uuid.UUID]int {
	out := map[uuid.UUID]int{}
	for _, request := range r.requests {
		if request.OrderID != orderID {
			continue
		}
		if claimed && !entity.ClaimsReturnQuantity(request.Status) {
			continue
		}
		if !claimed && request.Status != entity.ReturnCompleted {
			continue
		}
		for _, item := range request.Items {
			out[item.OrderItemID] += item.Quantity
		}
	}
	return out
}

func (r *memoryReturnRepo) CommittedRefundTotal(_ context.Context, orderID uuid.UUID) (int64, error) {
	var total int64
	for _, refund := range r.refunds {
		if refund.OrderID == orderID {
			total += refund.Amount
		}
	}
	return total, nil
}

func (r *memoryReturnRepo) UpdateDecision(_ context.Context, id uuid.UUID, from, to entity.ReturnStatus, note string, decidedBy uuid.UUID, decidedAt time.Time) error {
	request, ok := r.requests[id]
	if !ok || request.Status != from {
		return apperrors.Conflict("return request status changed")
	}
	request.Status = to
	request.AdminNote = note
	request.DecidedBy = &decidedBy
	request.DecidedAt = &decidedAt
	request.UpdatedAt = decidedAt
	return nil
}

func (r *memoryReturnRepo) CompleteItems(_ context.Context, requestID uuid.UUID, receivedAt time.Time, items []entity.ReturnRequestItem) error {
	request, ok := r.requests[requestID]
	if !ok || request.Status != entity.ReturnApproved {
		return apperrors.Conflict("return request is not approved")
	}
	byID := map[uuid.UUID]entity.ReturnRequestItem{}
	for _, item := range items {
		byID[item.ID] = item
	}
	for i := range request.Items {
		updated, ok := byID[request.Items[i].ID]
		if !ok || request.Items[i].IsResellable != nil {
			return apperrors.Conflict("return item was already received")
		}
		request.Items[i].IsResellable = updated.IsResellable
		request.Items[i].RefundAmount = updated.RefundAmount
	}
	request.Status = entity.ReturnCompleted
	request.ReceivedAt = &receivedAt
	request.UpdatedAt = receivedAt
	return nil
}

func (r *memoryReturnRepo) CreateRefund(_ context.Context, refund *entity.Refund) error {
	if _, exists := r.refunds[refund.ReturnRequestID]; exists {
		return apperrors.Conflict("refund already exists")
	}
	if refund.ID == uuid.Nil {
		refund.ID = uuid.New()
	}
	copied := *refund
	r.refunds[refund.ReturnRequestID] = &copied
	return nil
}

func (r *memoryReturnRepo) GetRefundByReturnID(_ context.Context, returnID uuid.UUID) (*entity.Refund, error) {
	refund, ok := r.refunds[returnID]
	if !ok {
		return nil, apperrors.NotFound("refund not found")
	}
	copied := *refund
	return &copied, nil
}

func (r *memoryReturnRepo) GetRefundByReturnIDForUpdate(ctx context.Context, returnID uuid.UUID) (*entity.Refund, error) {
	return r.GetRefundByReturnID(ctx, returnID)
}

func (r *memoryReturnRepo) SaveRefund(_ context.Context, refund *entity.Refund) error {
	if _, ok := r.refunds[refund.ReturnRequestID]; !ok {
		return apperrors.NotFound("refund not found")
	}
	copied := *refund
	r.refunds[refund.ReturnRequestID] = &copied
	return nil
}

func (r *memoryReturnRepo) ListProcessingRefunds(_ context.Context, limit int) ([]entity.Refund, error) {
	out := make([]entity.Refund, 0)
	for _, refund := range r.refunds {
		if refund.Method == entity.RefundMethodMidtrans && refund.Status == entity.RefundProcessing {
			out = append(out, *refund)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *memoryReturnRepo) ListRefundsByOrderID(_ context.Context, orderID uuid.UUID) ([]entity.Refund, error) {
	out := make([]entity.Refund, 0)
	for _, refund := range r.refunds {
		if refund.OrderID == orderID {
			out = append(out, *refund)
		}
	}
	return out, nil
}

func (r *memoryReturnRepo) SumSucceededRefunds(_ context.Context, from, to time.Time) (int64, error) {
	var total int64
	for _, refund := range r.refunds {
		if refund.Status != entity.RefundSucceeded || refund.RefundedAt == nil {
			continue
		}
		if refund.RefundedAt.Before(from) || !refund.RefundedAt.Before(to) {
			continue
		}
		total += refund.Amount
	}
	return total, nil
}

func (r *memoryReturnRepo) LockVariants(context.Context, []uuid.UUID) error { return nil }

func cloneReturn(request *entity.ReturnRequest) *entity.ReturnRequest {
	clone := *request
	clone.Items = append([]entity.ReturnRequestItem(nil), request.Items...)
	return &clone
}
