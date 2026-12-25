package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ReviewProductReader exposes active-product lookups for the review module.
type ReviewProductReader struct {
	store *postgres.Store
}

func NewReviewProductReader(store *postgres.Store) *ReviewProductReader {
	return &ReviewProductReader{store: store}
}

func (r *ReviewProductReader) FindActiveProductIDBySlug(ctx context.Context, slug string) (uuid.UUID, error) {
	const q = `SELECT id FROM products WHERE slug = $1 AND is_active = TRUE`
	var productID uuid.UUID
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, slug).Scan(&productID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, apperrors.NotFound("product not found")
		}
		return uuid.Nil, apperrors.Internal("failed to find product", err)
	}
	return productID, nil
}

func (r *ReviewProductReader) ProductExistsActive(ctx context.Context, productID uuid.UUID) (bool, error) {
	const q = `SELECT 1 FROM products WHERE id = $1 AND is_active = TRUE LIMIT 1`
	var marker int
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, productID).Scan(&marker)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, apperrors.Internal("failed to check product", err)
	}
	return true, nil
}
