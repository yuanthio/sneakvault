package repository

import (
	"context"
	"errors"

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
	ListAdminCategories(ctx context.Context) ([]entity.Category, error)
	ListBrands(ctx context.Context, limit int) ([]entity.Brand, error)
	ListProducts(ctx context.Context, query dto.ListProductsQuery) ([]entity.ProductListItem, int64, error)
	GetProductBySlug(ctx context.Context, slug string) (*entity.ProductDetail, error)
	GetVariantByID(ctx context.Context, variantID uuid.UUID) (*entity.ProductVariant, error)
	GetVariantSellable(ctx context.Context, variantID uuid.UUID) (*contracts.SellableVariant, error)
	ReserveStock(ctx context.Context, variantID uuid.UUID, quantity int) error
	ReleaseStock(ctx context.Context, variantID uuid.UUID, quantity int) error

	GetCategoryByID(ctx context.Context, id uuid.UUID) (*entity.Category, error)
	CreateCategory(ctx context.Context, category *entity.Category) error
	// UpdateCategory keeps the stored storefront flag when isStorefront is nil
	// and writes the resulting flag back to category.
	UpdateCategory(ctx context.Context, category *entity.Category, isStorefront *bool) error
	DeleteCategory(ctx context.Context, id uuid.UUID) error

	ListAdminProducts(ctx context.Context, query dto.AdminListProductsQuery) ([]entity.ProductListItem, int64, error)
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
	return r.listCategories(ctx, `SELECT `+categoryColumnsSQL+` FROM categories WHERE is_storefront = TRUE ORDER BY name ASC, id ASC`)
}

func (r *catalogRepository) ListAdminCategories(ctx context.Context) ([]entity.Category, error) {
	return r.listCategories(ctx, `SELECT `+categoryColumnsSQL+` FROM categories ORDER BY name ASC, id ASC`)
}

func (r *catalogRepository) listCategories(ctx context.Context, q string) ([]entity.Category, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q)
	if err != nil {
		return nil, apperrors.Internal("failed to list categories", err)
	}
	defer rows.Close()

	items := make([]entity.Category, 0)
	for rows.Next() {
		var item entity.Category
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &item.IsStorefront, &item.CreatedAt); err != nil {
			return nil, apperrors.Internal("failed to scan category", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating categories", err)
	}
	return items, nil
}

// ListBrands groups spellings that differ only by case or surrounding whitespace.
// Brands the filter would reject are left out so every option is usable.
func (r *catalogRepository) ListBrands(ctx context.Context, limit int) ([]entity.Brand, error) {
	const q = `
		SELECT MIN(` + brandNameSQL + ` COLLATE "C"), COUNT(*)
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE ` + storefrontProductSQL + `
			AND CHAR_LENGTH(` + brandNameSQL + `) BETWEEN 1 AND $1
		GROUP BY ` + brandKeySQL + `
		ORDER BY ` + brandKeySQL + `
		LIMIT $2
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, entity.MaxBrandRunes, limit)
	if err != nil {
		return nil, apperrors.Internal("failed to list brands", err)
	}
	defer rows.Close()

	items := make([]entity.Brand, 0)
	for rows.Next() {
		var item entity.Brand
		if err := rows.Scan(&item.Name, &item.ProductCount); err != nil {
			return nil, apperrors.Internal("failed to scan brand", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating brands", err)
	}
	return items, nil
}

func (r *catalogRepository) ListProducts(ctx context.Context, query dto.ListProductsQuery) ([]entity.ProductListItem, int64, error) {
	filter, orderSQL, err := catalogProductFilter(query)
	if err != nil {
		return nil, 0, err
	}
	return r.listProductPage(ctx, filter, orderSQL, query.Page, query.PageSize)
}

func catalogProductFilter(query dto.ListProductsQuery) (*productFilter, string, error) {
	filter := &productFilter{}
	filter.addStatic(storefrontProductSQL)
	filter.addCatalogSearch(query.Search)
	filter.addCategory(query.Category)
	filter.addBrand(query.Brand)
	if query.Size != "" {
		filter.add(`EXISTS (
			SELECT 1 FROM product_variants pv_size
			WHERE pv_size.product_id = p.id AND pv_size.size = $%d AND pv_size.stock > 0
		)`, query.Size)
	}
	if query.InStock != nil && *query.InStock {
		filter.addStatic(`EXISTS (
			SELECT 1 FROM product_variants pv_stock
			WHERE pv_stock.product_id = p.id AND pv_stock.stock > 0
		)`)
	}
	if query.MinPrice != nil {
		filter.add(`COALESCE((
			SELECT MIN(COALESCE(pv.price_override, p.base_price))
			FROM product_variants pv
			WHERE pv.product_id = p.id
		), p.base_price) >= $%d`, *query.MinPrice)
	}
	if query.MaxPrice != nil {
		filter.add(`COALESCE((
			SELECT MIN(COALESCE(pv.price_override, p.base_price))
			FROM product_variants pv
			WHERE pv.product_id = p.id
		), p.base_price) <= $%d`, *query.MaxPrice)
	}

	var orderSQL string
	switch query.Sort {
	case "price_asc":
		orderSQL = "min_price ASC, p.created_at DESC"
	case "price_desc":
		orderSQL = "min_price DESC, p.created_at DESC"
	case "newest", "":
		orderSQL = "p.created_at DESC"
	default:
		return nil, "", apperrors.Validation("invalid sort value")
	}
	return filter, orderSQL, nil
}

func (r *catalogRepository) GetProductBySlug(ctx context.Context, slug string) (*entity.ProductDetail, error) {
	const productSQL = `
		SELECT
			p.id, p.category_id, p.name, p.slug, p.brand, p.description, p.base_price, p.is_active, p.created_at, p.updated_at,
			c.id, c.name, c.slug, c.description, c.is_storefront, c.created_at
		FROM products p
		INNER JOIN categories c ON c.id = p.category_id
		WHERE p.slug = $1 AND ` + storefrontProductSQL + `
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
		&detail.Category.IsStorefront,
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
			p.id, p.name, p.slug, p.brand, p.base_price, p.is_active, c.is_storefront
		FROM product_variants pv
		INNER JOIN products p ON p.id = pv.product_id
		INNER JOIN categories c ON c.id = p.category_id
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
		&sellable.IsStorefront,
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
		SELECT stock, product_id
		FROM product_variants
		WHERE id = $1
		FOR UPDATE
	`
	var (
		stock     int
		productID uuid.UUID
	)
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, lockSQL, variantID).Scan(&stock, &productID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("variant not found")
		}
		return apperrors.Internal("failed to lock variant stock", err)
	}
	if err := r.lockStorefrontProduct(ctx, productID); err != nil {
		return err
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

// lockStorefrontProduct rechecks visibility after the variant lock and holds it until
// commit, so a product hidden or deactivated mid-checkout cannot be reserved.
// Rows are locked one at a time, product before category, to read the latest category.
func (r *catalogRepository) lockStorefrontProduct(ctx context.Context, productID uuid.UUID) error {
	q := r.store.QuerierFromContext(ctx)
	unavailable := apperrors.Conflict("product is not available for purchase")

	var (
		categoryID uuid.UUID
		isActive   bool
	)
	err := q.QueryRow(ctx, `SELECT category_id, is_active FROM products WHERE id = $1 FOR SHARE`, productID).
		Scan(&categoryID, &isActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return unavailable
	}
	if err != nil {
		return apperrors.Internal("failed to lock product", err)
	}
	if !isActive {
		return unavailable
	}

	var isStorefront bool
	err = q.QueryRow(ctx, `SELECT is_storefront FROM categories WHERE id = $1 FOR SHARE`, categoryID).Scan(&isStorefront)
	if errors.Is(err, pgx.ErrNoRows) {
		return unavailable
	}
	if err != nil {
		return apperrors.Internal("failed to lock category", err)
	}
	if !isStorefront {
		return unavailable
	}
	return nil
}

// ReleaseStock ignores storefront visibility so stock from older orders always comes back.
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
