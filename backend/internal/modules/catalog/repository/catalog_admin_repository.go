package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

func (r *catalogRepository) GetCategoryByID(ctx context.Context, id uuid.UUID) (*entity.Category, error) {
	const q = `SELECT id, name, slug, description, created_at FROM categories WHERE id = $1 LIMIT 1`
	var item entity.Category
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, id).Scan(
		&item.ID, &item.Name, &item.Slug, &item.Description, &item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("category not found")
		}
		return nil, apperrors.Internal("failed to get category", err)
	}
	return &item, nil
}

func (r *catalogRepository) CreateCategory(ctx context.Context, category *entity.Category) error {
	if category.ID == uuid.Nil {
		category.ID = uuid.New()
	}
	category.CreatedAt = time.Now().UTC()
	const q = `
		INSERT INTO categories (id, name, slug, description, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q, category.ID, category.Name, category.Slug, category.Description, category.CreatedAt,
	)
	return mapUniqueConflict(err, "category slug already exists", "failed to create category")
}

func (r *catalogRepository) UpdateCategory(ctx context.Context, category *entity.Category) error {
	const q = `
		UPDATE categories
		SET name = $2, slug = $3, description = $4
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q, category.ID, category.Name, category.Slug, category.Description,
	)
	if err != nil {
		return mapUniqueConflict(err, "category slug already exists", "failed to update category")
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("category not found")
	}
	return nil
}

func (r *catalogRepository) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM categories WHERE id = $1`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return apperrors.Conflict("category still has products")
		}
		return apperrors.Internal("failed to delete category", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("category not found")
	}
	return nil
}

func (r *catalogRepository) ListAdminProducts(ctx context.Context, page, pageSize int) ([]entity.ProductListItem, int64, error) {
	pagination := response.NormalizePagination(page, pageSize)
	const countSQL = `SELECT COUNT(*) FROM products`
	var total int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, countSQL).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count products", err)
	}

	const q = `
		SELECT
			p.id, p.category_id, c.slug, c.name, p.name, p.slug, p.brand, p.description, p.base_price,
			COALESCE((SELECT MIN(COALESCE(pv.price_override, p.base_price)) FROM product_variants pv WHERE pv.product_id = p.id), p.base_price),
			COALESCE((SELECT MAX(COALESCE(pv.price_override, p.base_price)) FROM product_variants pv WHERE pv.product_id = p.id), p.base_price),
			COALESCE((SELECT SUM(pv.stock) FROM product_variants pv WHERE pv.product_id = p.id), 0),
			COALESCE((SELECT pi.image_url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.is_primary DESC, pi.sort_order ASC LIMIT 1), ''),
			p.is_active,
			p.created_at
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		ORDER BY p.created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list admin products", err)
	}
	defer rows.Close()

	items := make([]entity.ProductListItem, 0)
	for rows.Next() {
		var item entity.ProductListItem
		if err := rows.Scan(
			&item.ID, &item.CategoryID, &item.CategorySlug, &item.CategoryName,
			&item.Name, &item.Slug, &item.Brand, &item.Description, &item.BasePrice,
			&item.MinPrice, &item.MaxPrice, &item.TotalStock, &item.PrimaryImage, &item.IsActive, &item.CreatedAt,
		); err != nil {
			return nil, 0, apperrors.Internal("failed to scan admin product", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, apperrors.Internal("failed while iterating admin products", err)
	}
	return items, total, nil
}

func (r *catalogRepository) GetProductByID(ctx context.Context, id uuid.UUID) (*entity.ProductDetail, error) {
	const productSQL = `
		SELECT
			p.id, p.category_id, p.name, p.slug, p.brand, p.description, p.base_price, p.is_active, p.created_at, p.updated_at,
			c.id, c.name, c.slug, c.description, c.created_at
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE p.id = $1
		LIMIT 1
	`
	var detail entity.ProductDetail
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, productSQL, id).Scan(
		&detail.Product.ID, &detail.Product.CategoryID, &detail.Product.Name, &detail.Product.Slug,
		&detail.Product.Brand, &detail.Product.Description, &detail.Product.BasePrice, &detail.Product.IsActive,
		&detail.Product.CreatedAt, &detail.Product.UpdatedAt,
		&detail.Category.ID, &detail.Category.Name, &detail.Category.Slug, &detail.Category.Description, &detail.Category.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("product not found")
		}
		return nil, apperrors.Internal("failed to get product", err)
	}

	images, err := r.listImages(ctx, detail.Product.ID)
	if err != nil {
		return nil, err
	}
	variants, err := r.listVariants(ctx, detail.Product.ID)
	if err != nil {
		return nil, err
	}
	detail.Images = images
	detail.Variants = variants
	detail.MinPrice = detail.Product.BasePrice
	detail.MaxPrice = detail.Product.BasePrice
	for i, variant := range variants {
		price := variant.EffectivePrice(detail.Product.BasePrice)
		if i == 0 || price < detail.MinPrice {
			detail.MinPrice = price
		}
		if i == 0 || price > detail.MaxPrice {
			detail.MaxPrice = price
		}
		detail.TotalStock += variant.Stock
	}
	return &detail, nil
}

func (r *catalogRepository) CreateProduct(ctx context.Context, product *entity.Product) error {
	if product.ID == uuid.Nil {
		product.ID = uuid.New()
	}
	now := time.Now().UTC()
	product.CreatedAt = now
	product.UpdatedAt = now
	const q = `
		INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q,
		product.ID, product.CategoryID, product.Name, product.Slug, product.Brand,
		product.Description, product.BasePrice, product.IsActive, product.CreatedAt, product.UpdatedAt,
	)
	return mapUniqueConflict(err, "product slug already exists", "failed to create product")
}

func (r *catalogRepository) UpdateProduct(ctx context.Context, product *entity.Product) error {
	product.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE products
		SET category_id = $2, name = $3, slug = $4, brand = $5, description = $6,
		    base_price = $7, is_active = $8, updated_at = $9
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q,
		product.ID, product.CategoryID, product.Name, product.Slug, product.Brand,
		product.Description, product.BasePrice, product.IsActive, product.UpdatedAt,
	)
	if err != nil {
		return mapUniqueConflict(err, "product slug already exists", "failed to update product")
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("product not found")
	}
	return nil
}

func (r *catalogRepository) DeactivateProduct(ctx context.Context, id uuid.UUID) error {
	const q = `UPDATE products SET is_active = FALSE, updated_at = NOW() WHERE id = $1`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id)
	if err != nil {
		return apperrors.Internal("failed to deactivate product", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("product not found")
	}
	return nil
}

func (r *catalogRepository) CreateVariant(ctx context.Context, variant *entity.ProductVariant) error {
	if variant.ID == uuid.Nil {
		variant.ID = uuid.New()
	}
	variant.UpdatedAt = time.Now().UTC()
	const q = `
		INSERT INTO product_variants (id, product_id, size, sku, price_override, stock, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q, variant.ID, variant.ProductID, variant.Size, variant.SKU, variant.PriceOverride, variant.Stock, variant.UpdatedAt,
	)
	return mapUniqueConflict(err, "variant size or sku already exists", "failed to create variant")
}

func (r *catalogRepository) UpdateVariant(ctx context.Context, variant *entity.ProductVariant) error {
	variant.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE product_variants
		SET size = $2, sku = $3, price_override = $4, stock = $5, updated_at = $6
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q, variant.ID, variant.Size, variant.SKU, variant.PriceOverride, variant.Stock, variant.UpdatedAt,
	)
	if err != nil {
		return mapUniqueConflict(err, "variant size or sku already exists", "failed to update variant")
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("variant not found")
	}
	return nil
}

func (r *catalogRepository) AddProductImage(ctx context.Context, image *entity.ProductImage) error {
	if image.ID == uuid.Nil {
		image.ID = uuid.New()
	}
	if !image.IsPrimary {
		return r.insertProductImage(ctx, image)
	}
	return r.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := r.lockProductImages(txCtx, image.ProductID); err != nil {
			return err
		}
		if err := r.ClearPrimaryImages(txCtx, image.ProductID); err != nil {
			return err
		}
		return r.insertProductImage(txCtx, image)
	})
}

func (r *catalogRepository) insertProductImage(ctx context.Context, image *entity.ProductImage) error {
	const q = `
		INSERT INTO product_images (id, product_id, image_url, is_primary, sort_order)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q, image.ID, image.ProductID, image.ImageURL, image.IsPrimary, image.SortOrder,
	)
	if err != nil {
		return mapUniqueConflict(err, "product already has a primary image", "failed to save product image")
	}
	return nil
}

func (r *catalogRepository) GetProductImage(ctx context.Context, imageID uuid.UUID) (*entity.ProductImage, error) {
	const q = `SELECT id, product_id, image_url, is_primary, sort_order FROM product_images WHERE id = $1`
	var image entity.ProductImage
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, imageID).Scan(
		&image.ID, &image.ProductID, &image.ImageURL, &image.IsPrimary, &image.SortOrder,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("product image not found")
		}
		return nil, apperrors.Internal("failed to get product image", err)
	}
	return &image, nil
}

func (r *catalogRepository) DeleteProductImage(ctx context.Context, imageID uuid.UUID) error {
	const q = `DELETE FROM product_images WHERE id = $1`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, imageID)
	if err != nil {
		return apperrors.Internal("failed to delete product image", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("product image not found")
	}
	return nil
}

func (r *catalogRepository) ClearPrimaryImages(ctx context.Context, productID uuid.UUID) error {
	const q = `UPDATE product_images SET is_primary = FALSE WHERE product_id = $1`
	if _, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, productID); err != nil {
		return apperrors.Internal("failed to clear primary images", err)
	}
	return nil
}

func (r *catalogRepository) SetPrimaryImage(ctx context.Context, productID, imageID uuid.UUID) error {
	return r.store.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := r.lockProductImages(txCtx, productID); err != nil {
			return err
		}

		image, err := r.GetProductImage(txCtx, imageID)
		if err != nil {
			return err
		}
		if image.ProductID != productID {
			return apperrors.NotFound("product image not found")
		}

		if err := r.ClearPrimaryImages(txCtx, productID); err != nil {
			return err
		}
		tag, err := r.store.QuerierFromContext(txCtx).Exec(
			txCtx,
			`UPDATE product_images SET is_primary = TRUE WHERE id = $1 AND product_id = $2`,
			imageID,
			productID,
		)
		if err != nil {
			return mapUniqueConflict(err, "product already has a primary image", "failed to set primary image")
		}
		if tag.RowsAffected() == 0 {
			return apperrors.NotFound("product image not found")
		}
		return nil
	})
}

func (r *catalogRepository) lockProductImages(ctx context.Context, productID uuid.UUID) error {
	// Lock gallery rows so concurrent primary changes serialize per product.
	rows, err := r.store.QuerierFromContext(ctx).Query(
		ctx,
		`SELECT id FROM product_images WHERE product_id = $1 FOR UPDATE`,
		productID,
	)
	if err != nil {
		return apperrors.Internal("failed to lock product images", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return apperrors.Internal("failed to scan locked product image", err)
		}
	}
	if err := rows.Err(); err != nil {
		return apperrors.Internal("failed while locking product images", err)
	}
	return nil
}

func (r *catalogRepository) CountProducts(ctx context.Context) (int64, error) {
	var total int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&total); err != nil {
		return 0, apperrors.Internal("failed to count products", err)
	}
	return total, nil
}

func (r *catalogRepository) ListLowStockVariants(ctx context.Context, maxStock int) ([]contracts.LowStockVariant, error) {
	const q = `
		SELECT v.id, v.product_id, p.name, p.slug, v.size, v.sku, v.stock
		FROM product_variants v
		JOIN products p ON p.id = v.product_id
		WHERE v.stock <= $1
		ORDER BY v.stock ASC, p.name ASC, v.size ASC
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, maxStock)
	if err != nil {
		return nil, apperrors.Internal("failed to list low stock variants", err)
	}
	defer rows.Close()

	items := make([]contracts.LowStockVariant, 0)
	for rows.Next() {
		var item contracts.LowStockVariant
		if err := rows.Scan(
			&item.VariantID,
			&item.ProductID,
			&item.ProductName,
			&item.ProductSlug,
			&item.Size,
			&item.SKU,
			&item.Stock,
		); err != nil {
			return nil, apperrors.Internal("failed to scan low stock variant", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating low stock variants", err)
	}
	return items, nil
}

func mapUniqueConflict(err error, conflictMsg, internalMsg string) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return apperrors.Conflict(conflictMsg)
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return apperrors.Validation("referenced record does not exist")
	}
	return apperrors.Internal(internalMsg, err)
}
