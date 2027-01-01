package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// SalesReport is the read-only aggregate for one admin report window.
type SalesReport struct {
	Revenue        int64
	ItemsSubtotal  int64
	DiscountAmount int64
	ShippingFee    int64
	PaidOrderCount int64
	RefundAmount   int64
	NetRevenue     int64
	TopProducts    []ProductSale
	SoldOutSizes   []SoldOutSize
}

// ProductSale is one product's paid movement inside a report window.
type ProductSale struct {
	ProductID    uuid.UUID
	ProductName  string
	ProductSlug  string
	SoldQuantity int64
	LineSubtotal int64
}

// SoldOutSize is a size variant ranked by paid quantity inside a report window.
type SoldOutSize struct {
	ProductID    uuid.UUID
	ProductName  string
	ProductSlug  string
	VariantID    uuid.UUID
	Size         string
	SKU          string
	SoldQuantity int64
	OrderCount   int64
}

const paidReportOrders = `
	status = ANY($3)
	AND paid_at IS NOT NULL
	AND paid_at >= $1
	AND paid_at < $2
`

func (r *orderRepository) ReportSales(ctx context.Context, from, to time.Time, statuses []string, limit int) (*SalesReport, error) {
	if limit < 1 {
		limit = 1
	}
	report := &SalesReport{
		TopProducts:  make([]ProductSale, 0),
		SoldOutSizes: make([]SoldOutSize, 0),
	}

	revenueQuery := `
		SELECT COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(items_subtotal), 0),
			COALESCE(SUM(discount_amount), 0),
			COALESCE(SUM(shipping_fee), 0),
			COUNT(*)
		FROM orders
		WHERE ` + paidReportOrders
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, revenueQuery, from, to, statuses).Scan(
		&report.Revenue,
		&report.ItemsSubtotal,
		&report.DiscountAmount,
		&report.ShippingFee,
		&report.PaidOrderCount,
	); err != nil {
		return nil, apperrors.Internal("failed to summarize report revenue", err)
	}

	products, err := r.reportTopProducts(ctx, from, to, statuses, limit)
	if err != nil {
		return nil, err
	}
	report.TopProducts = products

	sizes, err := r.reportSoldOutSizes(ctx, from, to, statuses, limit)
	if err != nil {
		return nil, err
	}
	report.SoldOutSizes = sizes
	return report, nil
}

func (r *orderRepository) reportTopProducts(ctx context.Context, from, to time.Time, statuses []string, limit int) ([]ProductSale, error) {
	const q = `
		SELECT v.product_id,
			(ARRAY_AGG(oi.product_name_snapshot ORDER BY o.paid_at DESC, o.id DESC))[1],
			p.slug,
			COALESCE(SUM(oi.quantity), 0),
			COALESCE(SUM(oi.subtotal), 0)
		FROM order_items oi
		INNER JOIN orders o ON o.id = oi.order_id
		INNER JOIN product_variants v ON v.id = oi.product_variant_id
		INNER JOIN products p ON p.id = v.product_id
		WHERE o.status = ANY($3)
			AND o.paid_at IS NOT NULL
			AND o.paid_at >= $1
			AND o.paid_at < $2
		GROUP BY v.product_id, p.slug
		ORDER BY SUM(oi.quantity) DESC, SUM(oi.subtotal) DESC,
			(ARRAY_AGG(oi.product_name_snapshot ORDER BY o.paid_at DESC, o.id DESC))[1] ASC
		LIMIT $4
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, from, to, statuses, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list report top products", err)
	}
	defer rows.Close()

	items := make([]ProductSale, 0)
	for rows.Next() {
		var item ProductSale
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.ProductSlug, &item.SoldQuantity, &item.LineSubtotal); err != nil {
			return nil, apperrors.Internal("failed to scan report top product", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating report top products", err)
	}
	return items, nil
}

func (r *orderRepository) reportSoldOutSizes(ctx context.Context, from, to time.Time, statuses []string, limit int) ([]SoldOutSize, error) {
	const q = `
		SELECT v.id, v.product_id,
			(ARRAY_AGG(oi.product_name_snapshot ORDER BY o.paid_at DESC, o.id DESC))[1],
			p.slug,
			(ARRAY_AGG(oi.size_snapshot ORDER BY o.paid_at DESC, o.id DESC))[1],
			v.sku,
			COALESCE(SUM(oi.quantity), 0), COUNT(DISTINCT o.id)
		FROM order_items oi
		INNER JOIN orders o ON o.id = oi.order_id
		INNER JOIN product_variants v ON v.id = oi.product_variant_id
		INNER JOIN products p ON p.id = v.product_id
		WHERE o.status = ANY($3)
			AND o.paid_at IS NOT NULL
			AND o.paid_at >= $1
			AND o.paid_at < $2
		GROUP BY v.id, v.product_id, p.slug, v.sku
		ORDER BY SUM(oi.quantity) DESC, COUNT(DISTINCT o.id) DESC,
			(ARRAY_AGG(oi.product_name_snapshot ORDER BY o.paid_at DESC, o.id DESC))[1] ASC,
			(ARRAY_AGG(oi.size_snapshot ORDER BY o.paid_at DESC, o.id DESC))[1] ASC
		LIMIT $4
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, from, to, statuses, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list report sold-out sizes", err)
	}
	defer rows.Close()

	items := make([]SoldOutSize, 0)
	for rows.Next() {
		var item SoldOutSize
		if err := rows.Scan(
			&item.VariantID,
			&item.ProductID,
			&item.ProductName,
			&item.ProductSlug,
			&item.Size,
			&item.SKU,
			&item.SoldQuantity,
			&item.OrderCount,
		); err != nil {
			return nil, apperrors.Internal("failed to scan report sold-out size", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating report sold-out sizes", err)
	}
	return items, nil
}
