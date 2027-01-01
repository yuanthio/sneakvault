package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
)

// ReturnItemRequest is one selected order line in a member return request.
type ReturnItemRequest struct {
	OrderItemID       string `json:"order_item_id" binding:"required"`
	Quantity          int    `json:"quantity" binding:"required"`
	ExchangeVariantID string `json:"exchange_variant_id"`
}

// CreateReturnRequest is the member payload for POST /orders/:order_number/returns.
// Refund amounts from the client are ignored; the backend calculates them later.
type CreateReturnRequest struct {
	Type   string              `json:"type" binding:"required"`
	Reason string              `json:"reason" binding:"required"`
	Items  []ReturnItemRequest `json:"items" binding:"required"`
}

// DecideReturnRequest is the admin payload for PUT /admin/returns/:id.
type DecideReturnRequest struct {
	Status    string `json:"status" binding:"required"`
	AdminNote string `json:"admin_note"`
}

// ReceiveReturnItemRequest marks one received line as sellable or not.
type ReceiveReturnItemRequest struct {
	ReturnItemID string `json:"return_item_id" binding:"required"`
	IsResellable *bool  `json:"is_resellable" binding:"required"`
}

// ReceiveReturnRequest is the admin payload for POST /admin/returns/:id/receive.
type ReceiveReturnRequest struct {
	Items []ReceiveReturnItemRequest `json:"items" binding:"required"`
}

// ManualRefundRequest completes or switches a refund to a manual transfer.
type ManualRefundRequest struct {
	ManualReference string `json:"manual_reference"`
}

// ReturnItemResponse is one line shown to the member or admin.
type ReturnItemResponse struct {
	ID                string `json:"id"`
	OrderItemID       string `json:"order_item_id"`
	Quantity          int    `json:"quantity"`
	ProductName       string `json:"product_name"`
	Size              string `json:"size"`
	UnitPrice         int64  `json:"unit_price"`
	ExchangeVariantID string `json:"exchange_variant_id,omitempty"`
	ExchangeSize      string `json:"exchange_size,omitempty"`
	IsResellable      *bool  `json:"is_resellable,omitempty"`
	RefundAmount      int64  `json:"refund_amount"`
}

// RefundResponse is the refund state attached to a completed return.
type RefundResponse struct {
	Amount          int64      `json:"amount"`
	Method          string     `json:"method"`
	Status          string     `json:"status"`
	ManualReference string     `json:"manual_reference,omitempty"`
	FailureReason   string     `json:"failure_reason,omitempty"`
	RefundedAt      *time.Time `json:"refunded_at,omitempty"`
}

// ReturnResponse is one return request with items and optional refund.
type ReturnResponse struct {
	ID          string               `json:"id"`
	OrderNumber string               `json:"order_number"`
	Type        string               `json:"type"`
	Reason      string               `json:"reason"`
	Status      string               `json:"status"`
	AdminNote   string               `json:"admin_note,omitempty"`
	DecidedAt   *time.Time           `json:"decided_at,omitempty"`
	ReceivedAt  *time.Time           `json:"received_at,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	Items       []ReturnItemResponse `json:"items"`
	Refund      *RefundResponse      `json:"refund,omitempty"`
}

// ToReturnResponse maps a stored return request to the API shape.
func ToReturnResponse(request entity.ReturnRequest) ReturnResponse {
	items := make([]ReturnItemResponse, 0, len(request.Items))
	for _, item := range request.Items {
		row := ReturnItemResponse{
			ID:           item.ID.String(),
			OrderItemID:  item.OrderItemID.String(),
			Quantity:     item.Quantity,
			ProductName:  item.ProductNameSnapshot,
			Size:         item.SizeSnapshot,
			UnitPrice:    item.UnitPrice,
			ExchangeSize: item.ExchangeSizeSnapshot,
			IsResellable: item.IsResellable,
			RefundAmount: item.RefundAmount,
		}
		if item.ExchangeVariantID != nil {
			row.ExchangeVariantID = item.ExchangeVariantID.String()
		}
		items = append(items, row)
	}
	response := ReturnResponse{
		ID:          request.ID.String(),
		OrderNumber: request.OrderNumber,
		Type:        string(request.Type),
		Reason:      request.Reason,
		Status:      string(request.Status),
		AdminNote:   request.AdminNote,
		DecidedAt:   request.DecidedAt,
		ReceivedAt:  request.ReceivedAt,
		CreatedAt:   request.CreatedAt,
		UpdatedAt:   request.UpdatedAt,
		Items:       items,
	}
	if request.Refund != nil {
		response.Refund = &RefundResponse{
			Amount:          request.Refund.Amount,
			Method:          string(request.Refund.Method),
			Status:          string(request.Refund.Status),
			ManualReference: request.Refund.ManualReference,
			FailureReason:   request.Refund.FailureReason,
			RefundedAt:      request.Refund.RefundedAt,
		}
	}
	return response
}

// ParseUUID parses a request identifier.
func ParseUUID(raw string) (uuid.UUID, error) {
	return uuid.Parse(raw)
}
