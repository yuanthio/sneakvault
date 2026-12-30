package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// CatalogRepository persists catalog reads, admin writes, and stock mutations.
type CatalogRepository interface {
	ListCategories(ctx context.Context) ([]entity.Category, error)
	ListProducts(ctx context.Context, query dto.ListProductsQuery) ([]entity.ProductListItem, int64, error)
	GetProductBySlug(ctx context.Context, slug string) (*entity.ProductDetail, error)
	GetVariantByID(ctx context.Context, variantID uuid.UUID) (*entity.ProductVariant, error)
	GetVariantSellable(ctx context.Context, variantID uuid.UUID) (*contracts.SellableVariant, error)
	ReserveStock(ctx context.Context, variantID uuid.UUID, quantity int) error
	ReleaseStock(ctx context.Context, variantID uuid.UUID, quantity int) error

	GetCategoryByID(ctx context.Context, id uuid.UUID) (*entity.Category, error)
	CreateCategory(ctx context.Context, category *entity.Category) error
	UpdateCategory(ctx context.Context, category *entity.Category) error
	DeleteCategory(ctx context.Context, id uuid.UUID) error

	ListAdminProducts(ctx context.Context, page, pageSize int) ([]entity.ProductListItem, int64, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (*entity.ProductDetail, error)
	CreateProduct(ctx context.Context, product *entity.Product) error
	UpdateProduct(ctx context.Context, product *entity.Product) error
	DeactivateProduct(ctx context.Context, id uuid.UUID) error

	CreateVariant(ctx context.Context, variant *entity.ProductVariant) error
	UpdateVariant(ctx context.Context, variant *entity.ProductVariant) error

	AddProductImage(ctx context.Context, image *entity.ProductImage) error
	GetProductImage(ctx context.Context, imageID uuid.UUID) (*entity.ProductImage, error)
	DeleteProductImage(ctx context.Context, imageID uuid.UUID) error
	ClearPrimaryImages(ctx context.Context, productID uuid.UUID) error
	SetPrimaryImage(ctx context.Context, productID, imageID uuid.UUID) error

	CountProducts(ctx context.Context) (int64, error)
	ListLowStockVariants(ctx context.Context, maxStock int) ([]contracts.LowStockVariant, error)
}

type catalogRepository struct {
	store *postgres.Store
}

func NewCatalogRepository(store *postgres.Store) CatalogRepository {
	return &catalogRepository{store: store}
}

func (r *catalogRepository) ListCategories(ctx context.Context) ([]entity.Category, error) {
	const q = `
		SELECT id, name, slug, description, created_at
		FROM categories
		ORDER BY name ASC
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q)
	if err != nil {
		return nil, apperrors.Internal("failed to list categories", err)
	}
	defer rows.Close()

	items := make([]entity.Category, 0)
	for rows.Next() {
		var item entity.Category
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &item.CreatedAt); err != nil {
			return nil, apperrors.Internal("failed to scan category", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating categories", err)
	}
	return items, nil
}

func (r *catalogRepository) ListProducts(ctx context.Context, query dto.ListProductsQuery) ([]entity.ProductListItem, int64, error) {
	args := make([]any, 0, 12)
	where := []string{"p.is_active = TRUE"}
	argPos := 1

	add := func(clause string, value any) {
		where = append(where, fmt.Sprintf(clause, argPos))
		args = append(args, value)
		argPos++
	}

	if query.Search != "" {
		pattern := "%" + strings.ToLower(query.Search) + "%"
		where = append(where, fmt.Sprintf("(LOWER(p.name) LIKE $%d OR LOWER(p.brand) LIKE $%d)", argPos, argPos))
		args = append(args, pattern)
		argPos++
	}
	if query.Category != "" {
		if id, err := uuid.Parse(query.Category); err == nil {
			add("p.category_id = $%d", id)
		} else {
			add("c.slug = $%d", strings.ToLower(query.Category))
		}
	}
	if query.Size != "" {
		add(`EXISTS (
			SELECT 1 FROM product_variants pv_size
			WHERE pv_size.product_id = p.id AND pv_size.size = $%d AND pv_size.stock > 0
		)`, query.Size)
	}
	if query.InStock != nil && *query.InStock {
		where = append(where, `EXISTS (
			SELECT 1 FROM product_variants pv_stock
			WHERE pv_stock.product_id = p.id AND pv_stock.stock > 0
		)`)
	}
	if query.MinPrice != nil {
		add(`COALESCE((
			SELECT MIN(COALESCE(pv.price_override, p.base_price))
			FROM product_variants pv
			WHERE pv.product_id = p.id
		), p.base_price) >= $%d`, *query.MinPrice)
	}
	if query.MaxPrice != nil {
		add(`COALESCE((
			SELECT MIN(COALESCE(pv.price_override, p.base_price))
			FROM product_variants pv
			WHERE pv.product_id = p.id
		), p.base_price) <= $%d`, *query.MaxPrice)
	}

	whereSQL := strings.Join(where, " AND ")
	var orderSQL string
	switch query.Sort {
	case "price_asc":
		orderSQL = "min_price ASC, p.created_at DESC"
	case "price_desc":
		orderSQL = "min_price DESC, p.created_at DESC"
	case "newest", "":
		orderSQL = "p.created_at DESC"
	default:
		return nil, 0, apperrors.Validation("invalid sort value")
	}

	countSQL := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE %s
	`, whereSQL)

	var total int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count products", err)
	}

	limitPos := argPos
	offsetPos := argPos + 1
	listArgs := append(append([]any{}, args...), query.PageSize, (query.Page-1)*query.PageSize)

	listSQL := fmt.Sprintf(`
		SELECT
			p.id,
			p.category_id,
			c.slug,
			c.name,
			p.name,
			p.slug,
			p.brand,
			p.description,
			p.base_price,
			COALESCE((
				SELECT MIN(COALESCE(pv.price_override, p.base_price))
				FROM product_variants pv WHERE pv.product_id = p.id
			), p.base_price) AS min_price,
			COALESCE((
				SELECT MAX(COALESCE(pv.price_override, p.base_price))
				FROM product_variants pv WHERE pv.product_id = p.id
			), p.base_price) AS max_price,
			COALESCE((
				SELECT SUM(pv.stock) FROM product_variants pv WHERE pv.product_id = p.id
			), 0) AS total_stock,
			COALESCE((
				SELECT pi.image_url
				FROM product_images pi
				WHERE pi.product_id = p.id
				ORDER BY pi.is_primary DESC, pi.sort_order ASC
				LIMIT 1
			), '') AS primary_image,
			p.created_at
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderSQL, limitPos, offsetPos)

	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list products", err)
	}
	defer rows.Close()

	items := make([]entity.ProductListItem, 0)
	for rows.Next() {
		var item entity.ProductListItem
		if err := rows.Scan(
			&item.ID,
			&item.CategoryID,
			&item.CategorySlug,
			&item.CategoryName,
			&item.Name,
			&item.Slug,
			&item.Brand,
			&item.Description,
			&item.BasePrice,
			&item.MinPrice,
			&item.MaxPrice,
			&item.TotalStock,
			&item.PrimaryImage,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, apperrors.Internal("failed to scan product list item", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, apperrors.Internal("failed while iterating products", err)
	}
	return items, total, nil
}

func (r *catalogRepository) GetProductBySlug(ctx context.Context, slug string) (*entity.ProductDetail, error) {
	const productSQL = `
		SELECT
			p.id, p.category_id, p.name, p.slug, p.brand, p.description, p.base_price, p.is_active, p.created_at, p.updated_at,
			c.id, c.name, c.slug, c.description, c.created_at
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE p.slug = $1 AND p.is_active = TRUE
		LIMIT 1
	`
	var detail entity.ProductDetail
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, productSQL, slug).Scan(
		&detail.Product.ID,
		&detail.Product.CategoryID,
		&detail.Product.Name,
		&detail.Product.Slug,
		&detail.Product.Brand,
		&detail.Product.Description,
		&detail.Product.BasePrice,
		&detail.Product.IsActive,
		&detail.Product.CreatedAt,
		&detail.Product.UpdatedAt,
		&detail.Category.ID,
		&detail.Category.Name,
		&detail.Category.Slug,
		&detail.Category.Description,
		&detail.Category.CreatedAt,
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

func (r *catalogRepository) listImages(ctx context.Context, productID uuid.UUID) ([]entity.ProductImage, error) {
	const q = `
		SELECT id, product_id, image_url, is_primary, sort_order
		FROM product_images
		WHERE product_id = $1
		ORDER BY is_primary DESC, sort_order ASC
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, productID)
	if err != nil {
		return nil, apperrors.Internal("failed to list product images", err)
	}
	defer rows.Close()

	items := make([]entity.ProductImage, 0)
	for rows.Next() {
		var item entity.ProductImage
		if err := rows.Scan(&item.ID, &item.ProductID, &item.ImageURL, &item.IsPrimary, &item.SortOrder); err != nil {
			return nil, apperrors.Internal("failed to scan product image", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *catalogRepository) listVariants(ctx context.Context, productID uuid.UUID) ([]entity.ProductVariant, error) {
	const q = `
		SELECT id, product_id, size, sku, price_override, stock, updated_at
		FROM product_variants
		WHERE product_id = $1
		ORDER BY size ASC
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, productID)
	if err != nil {
		return nil, apperrors.Internal("failed to list product variants", err)
	}
	defer rows.Close()

	items := make([]entity.ProductVariant, 0)
	for rows.Next() {
		var item entity.ProductVariant
		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Size,
			&item.SKU,
			&item.PriceOverride,
			&item.Stock,
			&item.UpdatedAt,
		); err != nil {
			return nil, apperrors.Internal("failed to scan product variant", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *catalogRepository) GetVariantByID(ctx context.Context, variantID uuid.UUID) (*entity.ProductVariant, error) {
	const q = `
		SELECT id, product_id, size, sku, price_override, stock, updated_at
		FROM product_variants
		WHERE id = $1
		LIMIT 1
	`
	var item entity.ProductVariant
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, variantID).Scan(
		&item.ID,
		&item.ProductID,
		&item.Size,
		&item.SKU,
		&item.PriceOverride,
		&item.Stock,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("variant not found")
		}
		return nil, apperrors.Internal("failed to get variant", err)
	}
	return &item, nil
}

func (r *catalogRepository) GetVariantSellable(ctx context.Context, variantID uuid.UUID) (*contracts.SellableVariant, error) {
	const q = `
		SELECT
			pv.id, pv.product_id, pv.size, pv.sku, pv.price_override, pv.stock, pv.updated_at,
			p.id, p.name, p.slug, p.brand, p.base_price, p.is_active
		FROM product_variants pv
		INNER JOIN products p ON p.id = pv.product_id
		WHERE pv.id = $1
		LIMIT 1
	`
	var (
		variant   entity.ProductVariant
		basePrice int64
		sellable  contracts.SellableVariant
	)
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, variantID).Scan(
		&variant.ID,
		&variant.ProductID,
		&variant.Size,
		&variant.SKU,
		&variant.PriceOverride,
		&variant.Stock,
		&variant.UpdatedAt,
		&sellable.ProductID,
		&sellable.ProductName,
		&sellable.ProductSlug,
		&sellable.Brand,
		&basePrice,
		&sellable.IsActive,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("variant not found")
		}
		return nil, apperrors.Internal("failed to get sellable variant", err)
	}
	sellable.Variant = variant
	sellable.UnitPrice = variant.EffectivePrice(basePrice)
	return &sellable, nil
}

func (r *catalogRepository) ReserveStock(ctx context.Context, variantID uuid.UUID, quantity int) error {
	if quantity <= 0 {
		return apperrors.Validation("quantity must be positive")
	}

	// Row lock so checkout cannot oversell under concurrent requests.
	const lockSQL = `
		SELECT stock
		FROM product_variants
		WHERE id = $1
		FOR UPDATE
	`
	var stock int
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, lockSQL, variantID).Scan(&stock); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("variant not found")
		}
		return apperrors.Internal("failed to lock variant stock", err)
	}
	if stock < quantity {
		return apperrors.Conflict("insufficient stock for selected size")
	}

	const updateSQL = `
		UPDATE product_variants
		SET stock = stock - $2, updated_at = NOW()
		WHERE id = $1
	`
	if _, err := r.store.QuerierFromContext(ctx).Exec(ctx, updateSQL, variantID, quantity); err != nil {
		return apperrors.Internal("failed to reserve stock", err)
	}
	return nil
}

func (r *catalogRepository) ReleaseStock(ctx context.Context, variantID uuid.UUID, quantity int) error {
	if quantity <= 0 {
		return apperrors.Validation("quantity must be positive")
	}
	const q = `
		UPDATE product_variants
		SET stock = stock + $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, variantID, quantity)
	if err != nil {
		return apperrors.Internal("failed to release stock", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("variant not found")
	}
	return nil
}
