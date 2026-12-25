package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	reviewcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/review/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ReviewPurchaseReader exposes owned-order lookups for the review module.
type ReviewPurchaseReader struct {
	store *postgres.Store
}

func NewReviewPurchaseReader(store *postgres.Store) *ReviewPurchaseReader {
	return &ReviewPurchaseReader{store: store}
}

func (r *ReviewPurchaseReader) FindOwnedOrderByNumber(
	ctx context.Context,
	userID uuid.UUID,
	orderNumber string,
) (*reviewcontracts.OwnedPurchase, error) {
	const q = `SELECT id, status FROM orders WHERE user_id = $1 AND order_number = $2`
	var order reviewcontracts.OwnedPurchase
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, userID, orderNumber).Scan(&order.ID, &order.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("order not found")
		}
		return nil, apperrors.Internal("failed to find order", err)
	}
	return &order, nil
}

func (r *ReviewPurchaseReader) OrderContainsProduct(ctx context.Context, orderID, productID uuid.UUID) (bool, error) {
	const q = `
		SELECT 1
		FROM order_items oi
		INNER JOIN product_variants pv ON pv.id = oi.product_variant_id
		WHERE oi.order_id = $1 AND pv.product_id = $2
		LIMIT 1
	`
	var marker int
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, orderID, productID).Scan(&marker)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, apperrors.Internal("failed to check order product", err)
	}
	return true, nil
}
