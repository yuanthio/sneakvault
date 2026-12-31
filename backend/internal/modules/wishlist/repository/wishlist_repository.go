package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// WishlistRepository persists member saved products.
type WishlistRepository interface {
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]entity.ListItem, error)
	Add(ctx context.Context, userID, productID uuid.UUID) error
	Remove(ctx context.Context, userID, productID uuid.UUID) error
	// ProductExistsActive reports whether the product is active in a storefront category.
	ProductExistsActive(ctx context.Context, productID uuid.UUID) (bool, error)
}

// storefrontProductSQL mirrors the catalog visibility rule for products p joined to categories c.
const storefrontProductSQL = "p.is_active = TRUE AND c.is_storefront = TRUE"

type wishlistRepository struct {
	store *postgres.Store
}

func NewWishlistRepository(store *postgres.Store) WishlistRepository {
	return &wishlistRepository{store: store}
}

func (r *wishlistRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]entity.ListItem, error) {
	const q = `
		SELECT
			p.id, p.name, p.slug, p.brand,
			COALESCE((SELECT MIN(COALESCE(pv.price_override, p.base_price)) FROM product_variants pv WHERE pv.product_id = p.id), p.base_price),
			COALESCE((SELECT MAX(COALESCE(pv.price_override, p.base_price)) FROM product_variants pv WHERE pv.product_id = p.id), p.base_price),
			COALESCE((SELECT SUM(pv.stock) FROM product_variants pv WHERE pv.product_id = p.id), 0),
			COALESCE((SELECT pi.image_url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.is_primary DESC, pi.sort_order ASC LIMIT 1), ''),
			w.created_at
		FROM wishlist_items w
		INNER JOIN products p ON p.id = w.product_id
		INNER JOIN categories c ON c.id = p.category_id
		WHERE w.user_id = $1 AND ` + storefrontProductSQL + `
		ORDER BY w.created_at DESC
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list wishlist", err)
	}
	defer rows.Close()

	items := make([]entity.ListItem, 0)
	for rows.Next() {
		var item entity.ListItem
		if err := rows.Scan(
			&item.ProductID, &item.Name, &item.Slug, &item.Brand,
			&item.MinPrice, &item.MaxPrice, &item.TotalStock, &item.PrimaryImage, &item.CreatedAt,
		); err != nil {
			return nil, apperrors.Internal("failed to scan wishlist item", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating wishlist", err)
	}
	return items, nil
}

func (r *wishlistRepository) Add(ctx context.Context, userID, productID uuid.UUID) error {
	// Visibility is rechecked in the insert so a product hidden after the first check is refused.
	const q = `
		INSERT INTO wishlist_items (id, user_id, product_id)
		SELECT $1::uuid, $2::uuid, p.id
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE p.id = $3 AND ` + storefrontProductSQL + `
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, uuid.New(), userID, productID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.Conflict("product already in wishlist")
		}
		return apperrors.Internal("failed to add wishlist item", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("product not found")
	}
	return nil
}

func (r *wishlistRepository) Remove(ctx context.Context, userID, productID uuid.UUID) error {
	const q = `DELETE FROM wishlist_items WHERE user_id = $1 AND product_id = $2`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, userID, productID)
	if err != nil {
		return apperrors.Internal("failed to remove wishlist item", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("wishlist item not found")
	}
	return nil
}

func (r *wishlistRepository) ProductExistsActive(ctx context.Context, productID uuid.UUID) (bool, error) {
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
