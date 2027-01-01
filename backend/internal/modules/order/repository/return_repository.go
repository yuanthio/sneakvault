package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ReturnRepository persists return requests, received items, and refunds.
type ReturnRepository interface {
	Create(ctx context.Context, request *entity.ReturnRequest) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.ReturnRequest, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.ReturnRequest, error)
	ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]entity.ReturnRequest, error)
	ListAdmin(ctx context.Context, status string, limit, offset int) ([]entity.ReturnRequest, int64, error)
	ClaimedQuantities(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]int, error)
	CompletedQuantities(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]int, error)
	CommittedRefundTotal(ctx context.Context, orderID uuid.UUID) (int64, error)
	UpdateDecision(ctx context.Context, id uuid.UUID, from, to entity.ReturnStatus, note string, decidedBy uuid.UUID, decidedAt time.Time) error
	CompleteItems(ctx context.Context, requestID uuid.UUID, receivedAt time.Time, items []entity.ReturnRequestItem) error
	CreateRefund(ctx context.Context, refund *entity.Refund) error
	GetRefundByReturnID(ctx context.Context, returnID uuid.UUID) (*entity.Refund, error)
	GetRefundByReturnIDForUpdate(ctx context.Context, returnID uuid.UUID) (*entity.Refund, error)
	SaveRefund(ctx context.Context, refund *entity.Refund) error
	ListProcessingRefunds(ctx context.Context, limit int) ([]entity.Refund, error)
	ListRefundsByOrderID(ctx context.Context, orderID uuid.UUID) ([]entity.Refund, error)
	SumSucceededRefunds(ctx context.Context, from, to time.Time) (int64, error)
	LockVariants(ctx context.Context, variantIDs []uuid.UUID) error
}

type returnRepository struct {
	store *postgres.Store
}

// NewReturnRepository builds the return persistence adapter.
func NewReturnRepository(store *postgres.Store) ReturnRepository {
	return &returnRepository{store: store}
}

const returnSelect = `
	r.id, r.order_id, o.order_number, r.user_id, r.type, r.reason, r.status,
	COALESCE(r.admin_note, ''), r.decided_by, r.decided_at, r.received_at, r.created_at, r.updated_at
`

func (r *returnRepository) Create(ctx context.Context, request *entity.ReturnRequest) error {
	if request == nil || len(request.Items) == 0 {
		return apperrors.Validation("return items are required")
	}
	now := time.Now().UTC()
	if request.ID == uuid.Nil {
		request.ID = uuid.New()
	}
	request.CreatedAt = now
	request.UpdatedAt = now
	q := r.store.QuerierFromContext(ctx)
	_, err := q.Exec(ctx, `
		INSERT INTO return_requests (
			id, order_id, user_id, type, reason, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, request.ID, request.OrderID, request.UserID, string(request.Type), request.Reason, string(request.Status), now, now)
	if err != nil {
		return apperrors.Internal("failed to create return request", err)
	}
	for i := range request.Items {
		item := &request.Items[i]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.ReturnRequestID = request.ID
		_, err := q.Exec(ctx, `
			INSERT INTO return_request_items (
				id, return_request_id, order_item_id, quantity, exchange_variant_id, exchange_size_snapshot, refund_amount
			) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), 0)
		`, item.ID, item.ReturnRequestID, item.OrderItemID, item.Quantity, item.ExchangeVariantID, item.ExchangeSizeSnapshot)
		if err != nil {
			return apperrors.Internal("failed to create return item", err)
		}
	}
	return nil
}

func (r *returnRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.ReturnRequest, error) {
	return r.getOne(ctx, `
		SELECT `+returnSelect+`
		FROM return_requests r
		INNER JOIN orders o ON o.id = r.order_id
		WHERE r.id = $1
	`, id)
}

func (r *returnRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.ReturnRequest, error) {
	// Lock the request after the order row so concurrent decisions cannot both complete it.
	return r.getOne(ctx, `
		SELECT `+returnSelect+`
		FROM return_requests r
		INNER JOIN orders o ON o.id = r.order_id
		WHERE r.id = $1
		FOR UPDATE OF r
	`, id)
}

func (r *returnRepository) ListByOrderID(ctx context.Context, orderID uuid.UUID) ([]entity.ReturnRequest, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT `+returnSelect+`
		FROM return_requests r
		INNER JOIN orders o ON o.id = r.order_id
		WHERE r.order_id = $1
		ORDER BY r.created_at DESC, r.id DESC
	`, orderID)
	if err != nil {
		return nil, apperrors.Internal("failed to list return requests", err)
	}
	defer rows.Close()
	requests, err := scanReturnRequests(rows)
	if err != nil {
		return nil, err
	}
	if err := r.attachDetails(ctx, requests); err != nil {
		return nil, err
	}
	return requests, nil
}

func (r *returnRepository) ListAdmin(ctx context.Context, status string, limit, offset int) ([]entity.ReturnRequest, int64, error) {
	where := ""
	args := []any{}
	if status != "" {
		where = " WHERE r.status = $1"
		args = append(args, status)
	}
	var total int64
	countSQL := `SELECT COUNT(*) FROM return_requests r` + where
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count return requests", err)
	}
	limitPlaceholder := len(args) + 1
	offsetPlaceholder := len(args) + 2
	listSQL := fmt.Sprintf(`
		SELECT %s
		FROM return_requests r
		INNER JOIN orders o ON o.id = r.order_id
		%s
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT $%d OFFSET $%d
	`, returnSelect, where, limitPlaceholder, offsetPlaceholder)
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list return requests", err)
	}
	defer rows.Close()
	requests, err := scanReturnRequests(rows)
	if err != nil {
		return nil, 0, err
	}
	if err := r.attachDetails(ctx, requests); err != nil {
		return nil, 0, err
	}
	return requests, total, nil
}

func (r *returnRepository) ClaimedQuantities(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]int, error) {
	return r.sumQuantities(ctx, orderID, []string{"PENDING", "APPROVED", "COMPLETED"})
}

func (r *returnRepository) CompletedQuantities(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]int, error) {
	return r.sumQuantities(ctx, orderID, []string{"COMPLETED"})
}

func (r *returnRepository) sumQuantities(ctx context.Context, orderID uuid.UUID, statuses []string) (map[uuid.UUID]int, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT i.order_item_id, COALESCE(SUM(i.quantity), 0)
		FROM return_request_items i
		INNER JOIN return_requests r ON r.id = i.return_request_id
		WHERE r.order_id = $1 AND r.status = ANY($2)
		GROUP BY i.order_item_id
	`, orderID, statuses)
	if err != nil {
		return nil, apperrors.Internal("failed to sum return quantities", err)
	}
	defer rows.Close()
	out := make(map[uuid.UUID]int)
	for rows.Next() {
		var id uuid.UUID
		var qty int
		if err := rows.Scan(&id, &qty); err != nil {
			return nil, apperrors.Internal("failed to scan return quantity", err)
		}
		out[id] = qty
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating return quantities", err)
	}
	return out, nil
}

func (r *returnRepository) CommittedRefundTotal(ctx context.Context, orderID uuid.UUID) (int64, error) {
	var total int64
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0) FROM refunds WHERE order_id = $1
	`, orderID).Scan(&total)
	if err != nil {
		return 0, apperrors.Internal("failed to sum order refunds", err)
	}
	return total, nil
}

func (r *returnRepository) UpdateDecision(
	ctx context.Context,
	id uuid.UUID,
	from, to entity.ReturnStatus,
	note string,
	decidedBy uuid.UUID,
	decidedAt time.Time,
) error {
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, `
		UPDATE return_requests
		SET status = $3,
			admin_note = NULLIF($4, ''),
			decided_by = $5,
			decided_at = $6,
			updated_at = NOW()
		WHERE id = $1 AND status = $2
	`, id, string(from), string(to), note, decidedBy, decidedAt)
	if err != nil {
		return apperrors.Internal("failed to update return decision", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.Conflict("return request status changed")
	}
	return nil
}

func (r *returnRepository) CompleteItems(ctx context.Context, requestID uuid.UUID, receivedAt time.Time, items []entity.ReturnRequestItem) error {
	q := r.store.QuerierFromContext(ctx)
	tag, err := q.Exec(ctx, `
		UPDATE return_requests
		SET status = 'COMPLETED', received_at = $2, updated_at = NOW()
		WHERE id = $1 AND status = 'APPROVED'
	`, requestID, receivedAt)
	if err != nil {
		return apperrors.Internal("failed to complete return request", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.Conflict("return request is not approved")
	}
	for _, item := range items {
		if item.IsResellable == nil {
			return apperrors.Validation("is_resellable is required")
		}
		itemTag, err := q.Exec(ctx, `
			UPDATE return_request_items
			SET is_resellable = $3, refund_amount = $4
			WHERE id = $1 AND return_request_id = $2 AND is_resellable IS NULL
		`, item.ID, requestID, *item.IsResellable, item.RefundAmount)
		if err != nil {
			return apperrors.Internal("failed to complete return item", err)
		}
		if itemTag.RowsAffected() == 0 {
			return apperrors.Conflict("return item was already received")
		}
	}
	return nil
}

func (r *returnRepository) CreateRefund(ctx context.Context, refund *entity.Refund) error {
	if refund == nil {
		return apperrors.Validation("refund is required")
	}
	now := time.Now().UTC()
	if refund.ID == uuid.Nil {
		refund.ID = uuid.New()
	}
	refund.CreatedAt = now
	refund.UpdatedAt = now
	_, err := r.store.QuerierFromContext(ctx).Exec(ctx, `
		INSERT INTO refunds (
			id, return_request_id, order_id, amount, method, status, refund_key, refund_key_issued_at,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10)
	`, refund.ID, refund.ReturnRequestID, refund.OrderID, refund.Amount, string(refund.Method), string(refund.Status),
		refund.RefundKey, refund.RefundKeyIssuedAt, now, now)
	if err != nil {
		return apperrors.Internal("failed to create refund", err)
	}
	return nil
}

func (r *returnRepository) GetRefundByReturnID(ctx context.Context, returnID uuid.UUID) (*entity.Refund, error) {
	return r.getRefund(ctx, `
		SELECT `+refundSelect+`
		FROM refunds f
		INNER JOIN orders o ON o.id = f.order_id
		WHERE f.return_request_id = $1
	`, returnID)
}

func (r *returnRepository) GetRefundByReturnIDForUpdate(ctx context.Context, returnID uuid.UUID) (*entity.Refund, error) {
	return r.getRefund(ctx, `
		SELECT `+refundSelect+`
		FROM refunds f
		INNER JOIN orders o ON o.id = f.order_id
		WHERE f.return_request_id = $1
		FOR UPDATE OF f
	`, returnID)
}

const refundSelect = `
	f.id, f.return_request_id, f.order_id, o.order_number, f.amount, f.method, f.status,
	COALESCE(f.refund_key, ''), f.refund_key_issued_at, COALESCE(f.manual_reference, ''),
	COALESCE(f.failure_reason, ''), f.processed_by, f.refunded_at, f.created_at, f.updated_at
`

func (r *returnRepository) SaveRefund(ctx context.Context, refund *entity.Refund) error {
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, `
		UPDATE refunds
		SET method = $2,
			status = $3,
			refund_key = NULLIF($4, ''),
			refund_key_issued_at = $5,
			manual_reference = NULLIF($6, ''),
			failure_reason = NULLIF($7, ''),
			processed_by = $8,
			refunded_at = $9,
			updated_at = NOW()
		WHERE id = $1
	`, refund.ID, string(refund.Method), string(refund.Status), refund.RefundKey, refund.RefundKeyIssuedAt,
		refund.ManualReference, refund.FailureReason, refund.ProcessedBy, refund.RefundedAt)
	if err != nil {
		return apperrors.Internal("failed to update refund", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("refund not found")
	}
	return nil
}

func (r *returnRepository) ListProcessingRefunds(ctx context.Context, limit int) ([]entity.Refund, error) {
	if limit < 1 {
		limit = 50
	}
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT `+refundSelect+`
		FROM refunds f
		INNER JOIN orders o ON o.id = f.order_id
		WHERE f.method = 'MIDTRANS' AND f.status = 'PROCESSING'
		ORDER BY f.updated_at ASC, f.id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list processing refunds", err)
	}
	defer rows.Close()
	return scanRefunds(rows)
}

func (r *returnRepository) ListRefundsByOrderID(ctx context.Context, orderID uuid.UUID) ([]entity.Refund, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT `+refundSelect+`
		FROM refunds f
		INNER JOIN orders o ON o.id = f.order_id
		WHERE f.order_id = $1
		ORDER BY f.created_at ASC
	`, orderID)
	if err != nil {
		return nil, apperrors.Internal("failed to list order refunds", err)
	}
	defer rows.Close()
	return scanRefunds(rows)
}

func (r *returnRepository) SumSucceededRefunds(ctx context.Context, from, to time.Time) (int64, error) {
	var total int64
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM refunds
		WHERE status = 'SUCCEEDED'
		  AND refunded_at IS NOT NULL
		  AND refunded_at >= $1
		  AND refunded_at < $2
	`, from, to).Scan(&total)
	if err != nil {
		return 0, apperrors.Internal("failed to sum succeeded refunds", err)
	}
	return total, nil
}

func (r *returnRepository) LockVariants(ctx context.Context, variantIDs []uuid.UUID) error {
	unique := make([]uuid.UUID, 0, len(variantIDs))
	seen := make(map[uuid.UUID]struct{}, len(variantIDs))
	for _, id := range variantIDs {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	sort.Slice(unique, func(i, j int) bool { return unique[i].String() < unique[j].String() })
	q := r.store.QuerierFromContext(ctx)
	for _, id := range unique {
		var locked uuid.UUID
		err := q.QueryRow(ctx, `SELECT id FROM product_variants WHERE id = $1 FOR UPDATE`, id).Scan(&locked)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("variant not found")
		}
		if err != nil {
			return apperrors.Internal("failed to lock variant", err)
		}
	}
	return nil
}

func (r *returnRepository) getOne(ctx context.Context, query string, id uuid.UUID) (*entity.ReturnRequest, error) {
	row := r.store.QuerierFromContext(ctx).QueryRow(ctx, query, id)
	request, err := scanReturnRequest(row)
	if err != nil {
		return nil, err
	}
	items, err := r.listItems(ctx, []uuid.UUID{request.ID})
	if err != nil {
		return nil, err
	}
	request.Items = items[request.ID]
	refund, err := r.GetRefundByReturnID(ctx, request.ID)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if err == nil {
		request.Refund = refund
	}
	return request, nil
}

func (r *returnRepository) attachDetails(ctx context.Context, requests []entity.ReturnRequest) error {
	if len(requests) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(requests))
	for _, request := range requests {
		ids = append(ids, request.ID)
	}
	items, err := r.listItems(ctx, ids)
	if err != nil {
		return err
	}
	refunds, err := r.listRefundsByReturnIDs(ctx, ids)
	if err != nil {
		return err
	}
	for i := range requests {
		requests[i].Items = items[requests[i].ID]
		if requests[i].Items == nil {
			requests[i].Items = []entity.ReturnRequestItem{}
		}
		if refund, ok := refunds[requests[i].ID]; ok {
			clone := refund
			requests[i].Refund = &clone
		}
	}
	return nil
}

func (r *returnRepository) listItems(ctx context.Context, requestIDs []uuid.UUID) (map[uuid.UUID][]entity.ReturnRequestItem, error) {
	grouped := make(map[uuid.UUID][]entity.ReturnRequestItem, len(requestIDs))
	if len(requestIDs) == 0 {
		return grouped, nil
	}
	idStrings := uuidStrings(requestIDs)
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT i.id, i.return_request_id, i.order_item_id, i.quantity, i.exchange_variant_id,
			COALESCE(i.exchange_size_snapshot, ''), i.is_resellable, i.refund_amount,
			oi.product_variant_id, pv.product_id, oi.product_name_snapshot, oi.size_snapshot,
			oi.unit_price, oi.quantity, oi.subtotal
		FROM return_request_items i
		INNER JOIN order_items oi ON oi.id = i.order_item_id
		INNER JOIN product_variants pv ON pv.id = oi.product_variant_id
		WHERE i.return_request_id = ANY($1::uuid[])
		ORDER BY i.return_request_id, oi.product_name_snapshot, oi.size_snapshot
	`, idStrings)
	if err != nil {
		return nil, apperrors.Internal("failed to list return items", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item entity.ReturnRequestItem
		if err := rows.Scan(
			&item.ID, &item.ReturnRequestID, &item.OrderItemID, &item.Quantity, &item.ExchangeVariantID,
			&item.ExchangeSizeSnapshot, &item.IsResellable, &item.RefundAmount,
			&item.ProductVariantID, &item.ProductID, &item.ProductNameSnapshot, &item.SizeSnapshot,
			&item.UnitPrice, &item.OrderQuantity, &item.OrderSubtotal,
		); err != nil {
			return nil, apperrors.Internal("failed to scan return item", err)
		}
		grouped[item.ReturnRequestID] = append(grouped[item.ReturnRequestID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating return items", err)
	}
	return grouped, nil
}

func (r *returnRepository) listRefundsByReturnIDs(ctx context.Context, requestIDs []uuid.UUID) (map[uuid.UUID]entity.Refund, error) {
	out := make(map[uuid.UUID]entity.Refund, len(requestIDs))
	if len(requestIDs) == 0 {
		return out, nil
	}
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT `+refundSelect+`
		FROM refunds f
		INNER JOIN orders o ON o.id = f.order_id
		WHERE f.return_request_id = ANY($1::uuid[])
	`, uuidStrings(requestIDs))
	if err != nil {
		return nil, apperrors.Internal("failed to list refunds", err)
	}
	defer rows.Close()
	refunds, err := scanRefunds(rows)
	if err != nil {
		return nil, err
	}
	for _, refund := range refunds {
		out[refund.ReturnRequestID] = refund
	}
	return out, nil
}

func (r *returnRepository) getRefund(ctx context.Context, query string, id uuid.UUID) (*entity.Refund, error) {
	refund, err := scanRefund(r.store.QuerierFromContext(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, err
	}
	return refund, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanReturnRequest(row rowScanner) (*entity.ReturnRequest, error) {
	var request entity.ReturnRequest
	var requestType, status string
	err := row.Scan(
		&request.ID, &request.OrderID, &request.OrderNumber, &request.UserID, &requestType, &request.Reason, &status,
		&request.AdminNote, &request.DecidedBy, &request.DecidedAt, &request.ReceivedAt, &request.CreatedAt, &request.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("return request not found")
	}
	if err != nil {
		return nil, apperrors.Internal("failed to scan return request", err)
	}
	request.Type = entity.ReturnType(requestType)
	request.Status = entity.ReturnStatus(status)
	request.Items = []entity.ReturnRequestItem{}
	return &request, nil
}

func scanReturnRequests(rows pgx.Rows) ([]entity.ReturnRequest, error) {
	requests := make([]entity.ReturnRequest, 0)
	for rows.Next() {
		request, err := scanReturnRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, *request)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating return requests", err)
	}
	return requests, nil
}

func scanRefund(row rowScanner) (*entity.Refund, error) {
	var refund entity.Refund
	var method, status string
	err := row.Scan(
		&refund.ID, &refund.ReturnRequestID, &refund.OrderID, &refund.OrderNumber, &refund.Amount, &method, &status,
		&refund.RefundKey, &refund.RefundKeyIssuedAt, &refund.ManualReference, &refund.FailureReason,
		&refund.ProcessedBy, &refund.RefundedAt, &refund.CreatedAt, &refund.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("refund not found")
	}
	if err != nil {
		return nil, apperrors.Internal("failed to scan refund", err)
	}
	refund.Method = entity.RefundMethod(method)
	refund.Status = entity.RefundStatus(status)
	return &refund, nil
}

func scanRefunds(rows pgx.Rows) ([]entity.Refund, error) {
	refunds := make([]entity.Refund, 0)
	for rows.Next() {
		refund, err := scanRefund(rows)
		if err != nil {
			return nil, err
		}
		refunds = append(refunds, *refund)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating refunds", err)
	}
	return refunds, nil
}

func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

func isNotFound(err error) bool {
	var appErr *apperrors.AppError
	return errors.As(err, &appErr) && appErr.Kind == apperrors.KindNotFound
}
