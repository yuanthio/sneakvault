package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ReviewProductReader exposes storefront product lookups for the review module.
type ReviewProductReader struct {
	store *postgres.Store
}

func NewReviewProductReader(store *postgres.Store) *ReviewProductReader {
	return &ReviewProductReader{store: store}
}

func (r *ReviewProductReader) FindActiveProductIDBySlug(ctx context.Context, slug string) (uuid.UUID, error) {
	const q = `
		SELECT p.id
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE p.slug = $1 AND ` + storefrontProductSQL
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
	const q = `
		SELECT 1
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE p.id = $1 AND ` + storefrontProductSQL + `
		LIMIT 1`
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
