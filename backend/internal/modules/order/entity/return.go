package entity

import (
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ReturnType distinguishes a refund return from a size exchange.
type ReturnType string

const (
	ReturnTypeReturn   ReturnType = "RETURN"
	ReturnTypeExchange ReturnType = "EXCHANGE"
)

// ReturnStatus is the lifecycle of one return request.
type ReturnStatus string

const (
	ReturnPending   ReturnStatus = "PENDING"
	ReturnApproved  ReturnStatus = "APPROVED"
	ReturnRejected  ReturnStatus = "REJECTED"
	ReturnCompleted ReturnStatus = "COMPLETED"
)

// RefundMethod is how money is returned after goods are received.
type RefundMethod string

const (
	RefundMethodMidtrans RefundMethod = "MIDTRANS"
	RefundMethodManual   RefundMethod = "MANUAL"
)

// RefundStatus is the lifecycle of one refund record.
type RefundStatus string

const (
	RefundProcessing     RefundStatus = "PROCESSING"
	RefundAwaitingManual RefundStatus = "AWAITING_MANUAL"
	RefundFailed         RefundStatus = "FAILED"
	RefundSucceeded      RefundStatus = "SUCCEEDED"
)

const (
	ReturnReasonMinLength = 10
	ReturnReasonMaxLength = 500
	AdminNoteMaxLength    = 500
	ManualReferenceMax    = 64
	ReturnWindow          = 7 * 24 * time.Hour
	RefundKeyReuseWindow  = 7 * 24 * time.Hour
)

// ReturnRequest is one member request to return or exchange delivered goods.
type ReturnRequest struct {
	ID          uuid.UUID
	OrderID     uuid.UUID
	OrderNumber string
	UserID      uuid.UUID
	Type        ReturnType
	Reason      string
	Status      ReturnStatus
	AdminNote   string
	DecidedBy   *uuid.UUID
	DecidedAt   *time.Time
	ReceivedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Items       []ReturnRequestItem
	Refund      *Refund
}

// ReturnRequestItem is one order line included in a return request.
type ReturnRequestItem struct {
	ID                   uuid.UUID
	ReturnRequestID      uuid.UUID
	OrderItemID          uuid.UUID
	Quantity             int
	ExchangeVariantID    *uuid.UUID
	ExchangeSizeSnapshot string
	IsResellable         *bool
	RefundAmount         int64
	ProductVariantID     uuid.UUID
	ProductID            uuid.UUID
	ProductNameSnapshot  string
	SizeSnapshot         string
	UnitPrice            int64
	OrderQuantity        int
	OrderSubtotal        int64
}

// Refund is the money movement created when a return is received.
type Refund struct {
	ID                uuid.UUID
	ReturnRequestID   uuid.UUID
	OrderID           uuid.UUID
	OrderNumber       string
	Amount            int64
	Method            RefundMethod
	Status            RefundStatus
	RefundKey         string
	RefundKeyIssuedAt *time.Time
	ManualReference   string
	FailureReason     string
	ProcessedBy       *uuid.UUID
	RefundedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ParseReturnType validates a request type.
func ParseReturnType(raw string) (ReturnType, bool) {
	switch ReturnType(strings.ToUpper(strings.TrimSpace(raw))) {
	case ReturnTypeReturn:
		return ReturnTypeReturn, true
	case ReturnTypeExchange:
		return ReturnTypeExchange, true
	default:
		return "", false
	}
}

// ParseReturnStatus validates a stored return status.
func ParseReturnStatus(raw string) (ReturnStatus, bool) {
	switch ReturnStatus(strings.ToUpper(strings.TrimSpace(raw))) {
	case ReturnPending, ReturnApproved, ReturnRejected, ReturnCompleted:
		return ReturnStatus(strings.ToUpper(strings.TrimSpace(raw))), true
	default:
		return "", false
	}
}

// ReturnWindowOpen reports whether now is within 7 x 24 hours after deliveredAt, inclusive.
func ReturnWindowOpen(deliveredAt *time.Time, now time.Time) bool {
	if deliveredAt == nil || deliveredAt.IsZero() {
		return false
	}
	deadline := deliveredAt.UTC().Add(ReturnWindow)
	return !now.UTC().After(deadline)
}

// ClaimsReturnQuantity reports whether a request status still consumes returnable quantity.
func ClaimsReturnQuantity(status ReturnStatus) bool {
	switch status {
	case ReturnPending, ReturnApproved, ReturnCompleted:
		return true
	default:
		return false
	}
}

// MidtransRefundSupported reports whether Refund API can return this payment type.
// Source checked 1 Jan 2027: credit_card, gopay, shopeepay, dana, ovo, qris, kredivo, akulaku.
func MidtransRefundSupported(paymentType string) bool {
	switch strings.ToLower(strings.TrimSpace(paymentType)) {
	case "credit_card", "gopay", "shopeepay", "dana", "ovo", "qris", "kredivo", "akulaku":
		return true
	default:
		return false
	}
}

// RefundKeyReusable reports whether the current key is still inside Midtrans's 7-day reuse window.
func RefundKeyReusable(issuedAt *time.Time, now time.Time) bool {
	if issuedAt == nil || issuedAt.IsZero() {
		return false
	}
	return !now.UTC().After(issuedAt.UTC().Add(RefundKeyReuseWindow))
}

// ItemNetValues splits discount_amount across items in proportion to subtotal.
// Remainders go to the largest fractional parts so the nets sum to items_subtotal - discount_amount.
func ItemNetValues(items []OrderItem, itemsSubtotal, discountAmount int64) (map[uuid.UUID]int64, bool) {
	if itemsSubtotal <= 0 || discountAmount < 0 || discountAmount > itemsSubtotal || len(items) == 0 {
		return nil, false
	}
	var subtotalSum int64
	type share struct {
		id        uuid.UUID
		subtotal  int64
		discount  int64
		remainder int64
	}
	shares := make([]share, 0, len(items))
	var allocated int64
	for _, item := range items {
		if item.Subtotal < 0 || item.Quantity < 1 {
			return nil, false
		}
		next, ok := AddMoney(subtotalSum, item.Subtotal)
		if !ok {
			return nil, false
		}
		subtotalSum = next
		var part, remainder int64
		if item.Subtotal > 0 && discountAmount > 0 {
			if discountAmount > (1<<63-1)/item.Subtotal {
				return nil, false
			}
			product := discountAmount * item.Subtotal
			part = product / itemsSubtotal
			remainder = product % itemsSubtotal
		}
		shares = append(shares, share{
			id:        item.ID,
			subtotal:  item.Subtotal,
			discount:  part,
			remainder: remainder,
		})
		allocated += part
	}
	if subtotalSum != itemsSubtotal {
		return nil, false
	}
	leftover := discountAmount - allocated
	sort.SliceStable(shares, func(i, j int) bool {
		if shares[i].remainder == shares[j].remainder {
			return shares[i].id.String() < shares[j].id.String()
		}
		return shares[i].remainder > shares[j].remainder
	})
	for i := int64(0); i < leftover; i++ {
		shares[i].discount++
	}
	nets := make(map[uuid.UUID]int64, len(shares))
	var netSum int64
	for _, row := range shares {
		if row.discount > row.subtotal {
			return nil, false
		}
		net := row.subtotal - row.discount
		nets[row.id] = net
		next, ok := AddMoney(netSum, net)
		if !ok {
			return nil, false
		}
		netSum = next
	}
	if netSum != itemsSubtotal-discountAmount {
		return nil, false
	}
	return nets, true
}

// CumulativeItemRefund is the Rupiah refund for the first returnedQty units of one item.
// The last unit absorbs the remainder so returning every unit refunds the full net value.
func CumulativeItemRefund(net int64, returnedQty, boughtQty int) (int64, bool) {
	if net < 0 || boughtQty < 1 || returnedQty < 0 || returnedQty > boughtQty {
		return 0, false
	}
	if returnedQty == 0 || net == 0 {
		return 0, true
	}
	if returnedQty == boughtQty {
		return net, true
	}
	if net > 0 && int64(returnedQty) > (1<<63-1)/net {
		return 0, false
	}
	return net * int64(returnedQty) / int64(boughtQty), true
}

// IncrementalItemRefund is the refund for this receipt after previously completed units.
func IncrementalItemRefund(net int64, previouslyReturned, quantity, boughtQty int) (int64, bool) {
	if quantity < 1 {
		return 0, false
	}
	before, ok := CumulativeItemRefund(net, previouslyReturned, boughtQty)
	if !ok {
		return 0, false
	}
	after, ok := CumulativeItemRefund(net, previouslyReturned+quantity, boughtQty)
	if !ok || after < before {
		return 0, false
	}
	return after - before, true
}
