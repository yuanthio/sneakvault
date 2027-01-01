package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// OrderRepository persists orders and line items.
type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	UpdateSnapDetails(ctx context.Context, orderID uuid.UUID, snapToken, snapRedirectURL string) error
	UpdateStatus(ctx context.Context, orderID uuid.UUID, status entity.Status) error
	UpdatePaymentOutcome(ctx context.Context, orderID uuid.UUID, status entity.Status, paymentType string, paidAt *time.Time) error
	UpdateFulfillment(ctx context.Context, orderID uuid.UUID, status entity.Status, trackingNumber string, shippedAt, deliveredAt *time.Time) error
	GetByID(ctx context.Context, orderID uuid.UUID) (*entity.Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error)
	GetByOrderNumberForUpdate(ctx context.Context, orderNumber string) (*entity.Order, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]entity.Order, int64, error)
	ListRecentNotifiable(ctx context.Context, userID uuid.UUID, limit int) ([]entity.Order, error)
	ListPendingOrders(ctx context.Context, cursor PendingReconcileCursor, limit int) ([]PendingOrder, error)
	ListAll(ctx context.Context, filter AdminOrderFilter, limit, offset int) ([]entity.Order, int64, error)
	CountByStatus(ctx context.Context) (map[entity.Status]int64, error)
	ReportSales(ctx context.Context, from, to time.Time, statuses []string, limit int) (*SalesReport, error)
}

// AdminOrderFilter narrows the store-wide order list.
type AdminOrderFilter struct {
	Status      string
	OrderNumber string
}

// PendingReconcileCursor resumes a periodic scan after the last processed PENDING order.
type PendingReconcileCursor struct {
	CreatedAt   time.Time
	OrderNumber string
	Set         bool
}

// PendingOrder is the minimum order identity needed for payment reconciliation.
type PendingOrder struct {
	OrderNumber string
	CreatedAt   time.Time
}

const orderSelectColumns = `
	id, order_number, user_id, shipping_address_snapshot, items_subtotal, shipping_fee,
	discount_amount, COALESCE(coupon_code, ''), total_amount, status,
	COALESCE(snap_token, ''), COALESCE(snap_redirect_url, ''), COALESCE(payment_type, ''),
	paid_at, created_at, updated_at, COALESCE(tracking_number, ''), shipped_at, delivered_at
`

type orderRepository struct {
	store *postgres.Store
}

func NewOrderRepository(store *postgres.Store) OrderRepository {
	return &orderRepository{store: store}
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	if order == nil {
		return apperrors.Validation("order is required")
	}
	if len(order.Items) == 0 {
		return apperrors.Validation("order items are required")
	}

	now := time.Now().UTC()
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	if order.Status == "" {
		order.Status = entity.StatusPending
	}
	order.CreatedAt = now
	order.UpdatedAt = now

	snapshot, err := json.Marshal(order.ShippingAddressSnapshot)
	if err != nil {
		return apperrors.Internal("failed to marshal shipping address snapshot", err)
	}

	const insertOrder = `
		INSERT INTO orders (
			id, order_number, user_id, shipping_address_snapshot,
			items_subtotal, shipping_fee, discount_amount, coupon_code, total_amount, status,
			snap_token, snap_redirect_url, payment_type, paid_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4::jsonb,
			$5, $6, $7, NULLIF($8, ''), $9, $10,
			NULLIF($11, ''), NULLIF($12, ''), NULLIF($13, ''), $14, $15, $16
		)
	`
	q := r.store.QuerierFromContext(ctx)
	if _, err := q.Exec(
		ctx,
		insertOrder,
		order.ID,
		order.OrderNumber,
		order.UserID,
		snapshot,
		order.ItemsSubtotal,
		order.ShippingFee,
		order.DiscountAmount,
		order.CouponCode,
		order.TotalAmount,
		string(order.Status),
		order.SnapToken,
		order.SnapRedirectURL,
		order.PaymentType,
		order.PaidAt,
		order.CreatedAt,
		order.UpdatedAt,
	); err != nil {
		return apperrors.Internal("failed to create order", err)
	}

	const insertItem = `
		INSERT INTO order_items (
			id, order_id, product_variant_id, product_name_snapshot, size_snapshot,
			unit_price, quantity, subtotal
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	for i := range order.Items {
		item := &order.Items[i]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.OrderID = order.ID
		if _, err := q.Exec(
			ctx,
			insertItem,
			item.ID,
			item.OrderID,
			item.ProductVariantID,
			item.ProductNameSnapshot,
			item.SizeSnapshot,
			item.UnitPrice,
			item.Quantity,
			item.Subtotal,
		); err != nil {
			return apperrors.Internal("failed to create order item", err)
		}
	}
	return nil
}

func (r *orderRepository) UpdateSnapDetails(ctx context.Context, orderID uuid.UUID, snapToken, snapRedirectURL string) error {
	const q = `
		UPDATE orders
		SET snap_token = $2, snap_redirect_url = $3, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, orderID, snapToken, snapRedirectURL)
	if err != nil {
		return apperrors.Internal("failed to update snap details", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("order not found")
	}
	return nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, orderID uuid.UUID, status entity.Status) error {
	const q = `
		UPDATE orders
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, orderID, string(status))
	if err != nil {
		return apperrors.Internal("failed to update order status", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("order not found")
	}
	return nil
}

func (r *orderRepository) UpdatePaymentOutcome(
	ctx context.Context,
	orderID uuid.UUID,
	status entity.Status,
	paymentType string,
	paidAt *time.Time,
) error {
	const q = `
		UPDATE orders
		SET status = $2,
			payment_type = NULLIF($3, ''),
			paid_at = $4,
			updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, orderID, string(status), paymentType, paidAt)
	if err != nil {
		return apperrors.Internal("failed to update payment outcome", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("order not found")
	}
	return nil
}

func (r *orderRepository) UpdateFulfillment(
	ctx context.Context,
	orderID uuid.UUID,
	status entity.Status,
	trackingNumber string,
	shippedAt, deliveredAt *time.Time,
) error {
	const q = `
		UPDATE orders
		SET status = $2,
			tracking_number = NULLIF($3, ''),
			shipped_at = COALESCE($4, shipped_at),
			delivered_at = COALESCE($5, delivered_at),
			updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, orderID, string(status), trackingNumber, shippedAt, deliveredAt)
	if err != nil {
		return apperrors.Internal("failed to update order fulfillment", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("order not found")
	}
	return nil
}

func (r *orderRepository) GetByID(ctx context.Context, orderID uuid.UUID) (*entity.Order, error) {
	return r.getOne(ctx, `
		SELECT `+orderSelectColumns+`
		FROM orders
		WHERE id = $1
		LIMIT 1
	`, orderID)
}

func (r *orderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error) {
	return r.getOne(ctx, `
		SELECT `+orderSelectColumns+`
		FROM orders
		WHERE order_number = $1
		LIMIT 1
	`, orderNumber)
}

func (r *orderRepository) GetByOrderNumberForUpdate(ctx context.Context, orderNumber string) (*entity.Order, error) {
	// Row lock keeps webhook, cancel, and fulfillment transitions idempotent under concurrency.
	return r.getOne(ctx, `
		SELECT `+orderSelectColumns+`
		FROM orders
		WHERE order_number = $1
		LIMIT 1
		FOR UPDATE
	`, orderNumber)
}

func (r *orderRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]entity.Order, int64, error) {
	var total int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count orders", err)
	}
	q := `
		SELECT ` + orderSelectColumns + `
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	orders, err := r.scanOrderPage(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (r *orderRepository) ListRecentNotifiable(ctx context.Context, userID uuid.UUID, limit int) ([]entity.Order, error) {
	if limit < 1 {
		limit = 20
	}
	q := `
		SELECT ` + orderSelectColumns + `
		FROM orders
		WHERE user_id = $1
		  AND status IN ('PAID', 'CANCELLED', 'EXPIRED', 'FAILED', 'PROCESSING', 'SHIPPED', 'DELIVERED')
		ORDER BY updated_at DESC, created_at DESC
		LIMIT $2
	`
	return r.scanOrderPage(ctx, q, userID, limit)
}

func (r *orderRepository) ListPendingOrders(ctx context.Context, cursor PendingReconcileCursor, limit int) ([]PendingOrder, error) {
	if limit < 1 {
		limit = 50
	}

	query := `
		SELECT order_number, created_at
		FROM orders
		WHERE status = 'PENDING'
		ORDER BY created_at ASC, order_number ASC
		LIMIT $1
	`
	args := []any{limit}
	if cursor.Set {
		query = `
			SELECT order_number, created_at
			FROM orders
			WHERE status = 'PENDING'
			  AND (created_at, order_number) > ($1, $2)
			ORDER BY created_at ASC, order_number ASC
			LIMIT $3
		`
		args = []any{cursor.CreatedAt, cursor.OrderNumber, limit}
	}

	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, apperrors.Internal("failed to list pending orders", err)
	}
	defer rows.Close()

	orders := make([]PendingOrder, 0)
	for rows.Next() {
		var item PendingOrder
		if err := rows.Scan(&item.OrderNumber, &item.CreatedAt); err != nil {
			return nil, apperrors.Internal("failed to scan pending order", err)
		}
		orders = append(orders, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed to iterate pending orders", err)
	}
	return orders, nil
}

func (r *orderRepository) ListAll(ctx context.Context, filter AdminOrderFilter, limit, offset int) ([]entity.Order, int64, error) {
	where, args := adminOrderWhere(filter)
	countSQL := `SELECT COUNT(*) FROM orders` + where
	var total int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count orders", err)
	}

	limitPlaceholder := len(args) + 1
	offsetPlaceholder := len(args) + 2
	listSQL := fmt.Sprintf(`
		SELECT %s
		FROM orders
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, orderSelectColumns, where, limitPlaceholder, offsetPlaceholder)
	listArgs := append(append([]any{}, args...), limit, offset)
	orders, err := r.scanOrderPage(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (r *orderRepository) CountByStatus(ctx context.Context) (map[entity.Status]int64, error) {
	const q = `SELECT status, COUNT(*) FROM orders GROUP BY status`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q)
	if err != nil {
		return nil, apperrors.Internal("failed to count orders by status", err)
	}
	defer rows.Close()

	counts := make(map[entity.Status]int64)
	for rows.Next() {
		var (
			status string
			total  int64
		)
		if err := rows.Scan(&status, &total); err != nil {
			return nil, apperrors.Internal("failed to scan order status count", err)
		}
		counts[entity.Status(status)] = total
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating order status counts", err)
	}
	return counts, nil
}

func adminOrderWhere(filter AdminOrderFilter) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if status := strings.TrimSpace(filter.Status); status != "" {
		args = append(args, status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if orderNumber := strings.TrimSpace(filter.OrderNumber); orderNumber != "" {
		args = append(args, "%"+escapeLike(orderNumber)+"%")
		clauses = append(clauses, fmt.Sprintf(`order_number ILIKE $%d ESCAPE '\'`, len(args)))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

func (r *orderRepository) scanOrderPage(ctx context.Context, query string, args ...any) ([]entity.Order, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, apperrors.Internal("failed to list orders", err)
	}
	defer rows.Close()

	orders := make([]entity.Order, 0)
	for rows.Next() {
		var (
			order    entity.Order
			snapshot []byte
			status   string
		)
		if err := rows.Scan(
			&order.ID,
			&order.OrderNumber,
			&order.UserID,
			&snapshot,
			&order.ItemsSubtotal,
			&order.ShippingFee,
			&order.DiscountAmount,
			&order.CouponCode,
			&order.TotalAmount,
			&status,
			&order.SnapToken,
			&order.SnapRedirectURL,
			&order.PaymentType,
			&order.PaidAt,
			&order.CreatedAt,
			&order.UpdatedAt,
			&order.TrackingNumber,
			&order.ShippedAt,
			&order.DeliveredAt,
		); err != nil {
			return nil, apperrors.Internal("failed to scan order", err)
		}
		order.Status = entity.Status(status)
		if err := json.Unmarshal(snapshot, &order.ShippingAddressSnapshot); err != nil {
			return nil, apperrors.Internal("failed to unmarshal shipping address snapshot", err)
		}
		order.Items = []entity.OrderItem{}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating orders", err)
	}
	rows.Close()

	if err := r.attachOrderItems(ctx, orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *orderRepository) getOne(ctx context.Context, query string, arg any) (*entity.Order, error) {
	var (
		order    entity.Order
		snapshot []byte
		status   string
	)
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, query, arg).Scan(
		&order.ID,
		&order.OrderNumber,
		&order.UserID,
		&snapshot,
		&order.ItemsSubtotal,
		&order.ShippingFee,
		&order.DiscountAmount,
		&order.CouponCode,
		&order.TotalAmount,
		&status,
		&order.SnapToken,
		&order.SnapRedirectURL,
		&order.PaymentType,
		&order.PaidAt,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.TrackingNumber,
		&order.ShippedAt,
		&order.DeliveredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("order not found")
		}
		return nil, apperrors.Internal("failed to get order", err)
	}
	order.Status = entity.Status(status)
	if err := json.Unmarshal(snapshot, &order.ShippingAddressSnapshot); err != nil {
		return nil, apperrors.Internal("failed to unmarshal shipping address snapshot", err)
	}

	items, err := r.listItems(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	order.Items = items
	return &order, nil
}

func (r *orderRepository) listItems(ctx context.Context, orderID uuid.UUID) ([]entity.OrderItem, error) {
	grouped, err := r.listItemsByOrderIDs(ctx, []uuid.UUID{orderID})
	if err != nil {
		return nil, err
	}
	items := grouped[orderID]
	if items == nil {
		return []entity.OrderItem{}, nil
	}
	return items, nil
}

func (r *orderRepository) attachOrderItems(ctx context.Context, orders []entity.Order) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(orders))
	for _, order := range orders {
		ids = append(ids, order.ID)
	}
	grouped, err := r.listItemsByOrderIDs(ctx, ids)
	if err != nil {
		return err
	}
	assignOrderItems(orders, grouped)
	return nil
}

// orderItemsQuery loads line items and the current product preview photo.
// Photos prefer is_primary, then the lowest sort_order when no primary row exists.
const orderItemsQuery = `
		SELECT oi.id, oi.order_id, oi.product_variant_id, pv.product_id, p.slug,
			oi.product_name_snapshot, oi.size_snapshot, oi.unit_price, oi.quantity, oi.subtotal,
			COALESCE(preview.image_url, '') AS primary_image
		FROM order_items oi
		INNER JOIN product_variants pv ON pv.id = oi.product_variant_id
		INNER JOIN products p ON p.id = pv.product_id
		LEFT JOIN LATERAL (
			SELECT pi.image_url
			FROM product_images pi
			WHERE pi.product_id = p.id
			ORDER BY pi.is_primary DESC, pi.sort_order ASC
			LIMIT 1
		) preview ON true
		WHERE oi.order_id = ANY($1::uuid[])
		ORDER BY oi.order_id ASC, oi.product_name_snapshot ASC, oi.size_snapshot ASC
	`

func (r *orderRepository) listItemsByOrderIDs(ctx context.Context, orderIDs []uuid.UUID) (map[uuid.UUID][]entity.OrderItem, error) {
	grouped := make(map[uuid.UUID][]entity.OrderItem, len(orderIDs))
	if len(orderIDs) == 0 {
		return grouped, nil
	}

	idStrings := make([]string, 0, len(orderIDs))
	for _, orderID := range orderIDs {
		idStrings = append(idStrings, orderID.String())
		grouped[orderID] = []entity.OrderItem{}
	}

	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, orderItemsQuery, idStrings)
	if err != nil {
		return nil, apperrors.Internal("failed to list order items", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.ProductVariantID,
			&item.ProductID,
			&item.ProductSlug,
			&item.ProductNameSnapshot,
			&item.SizeSnapshot,
			&item.UnitPrice,
			&item.Quantity,
			&item.Subtotal,
			&item.PrimaryImage,
		); err != nil {
			return nil, apperrors.Internal("failed to scan order item", err)
		}
		grouped[item.OrderID] = append(grouped[item.OrderID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating order items", err)
	}
	return grouped, nil
}

func assignOrderItems(orders []entity.Order, grouped map[uuid.UUID][]entity.OrderItem) {
	for i := range orders {
		items := grouped[orders[i].ID]
		if items == nil {
			items = []entity.OrderItem{}
		}
		orders[i].Items = items
	}
}
