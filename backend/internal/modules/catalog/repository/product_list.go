package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// storefrontProductSQL is the public visibility rule for products p joined to categories c.
const storefrontProductSQL = "p.is_active = TRUE AND c.is_storefront = TRUE"

const categoryColumnsSQL = "id, name, slug, description, is_storefront, created_at"

// productListSelectSQL aggregates price and stock per product in a single pass.
// The low-stock bound is a compile-time constant, never user input.
var productListSelectSQL = fmt.Sprintf(`
	SELECT
		p.id, p.category_id, c.slug, c.name, p.name, p.slug, p.brand, p.description, p.base_price,
		COALESCE(agg.min_price, p.base_price) AS min_price,
		COALESCE(agg.max_price, p.base_price) AS max_price,
		agg.total_stock,
		agg.available_size_count,
		agg.low_stock_size_count,
		COALESCE((
			SELECT pi.image_url
			FROM product_images pi
			WHERE pi.product_id = p.id
			ORDER BY pi.is_primary DESC, pi.sort_order ASC
			LIMIT 1
		), '') AS primary_image,
		p.is_active,
		p.created_at
	FROM products p
	INNER JOIN categories c ON c.id = p.category_id
	CROSS JOIN LATERAL (
		SELECT
			MIN(COALESCE(pv.price_override, p.base_price)) AS min_price,
			MAX(COALESCE(pv.price_override, p.base_price)) AS max_price,
			COALESCE(SUM(pv.stock), 0) AS total_stock,
			COUNT(*) FILTER (WHERE pv.stock > 0) AS available_size_count,
			COUNT(*) FILTER (WHERE pv.stock BETWEEN 1 AND %d) AS low_stock_size_count
		FROM product_variants pv
		WHERE pv.product_id = p.id
	) agg
`, entity.LowStockThreshold)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func likeContainsPattern(search string) string {
	return "%" + likeEscaper.Replace(search) + "%"
}

// productFilter accumulates parameterized WHERE clauses for product lists.
type productFilter struct {
	where []string
	args  []any
}

func (f *productFilter) addStatic(clause string) {
	f.where = append(f.where, clause)
}

func (f *productFilter) add(clause string, value any) {
	f.args = append(f.args, value)
	f.where = append(f.where, fmt.Sprintf(clause, len(f.args)))
}

// brandWhitespaceSQL lists every character strings.TrimSpace removes, so stored
// brands and filter values are trimmed alike. Keep it in sync with migration 000019.
const brandWhitespaceSQL = `E' \t\n\u000b\f\r\u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000'`

const (
	brandNameSQL = `BTRIM(p.brand, ` + brandWhitespaceSQL + `)`
	// Case folding stays in SQL so the filter and the brand list always agree.
	brandKeySQL = `LOWER(` + brandNameSQL + `)`
)

// addCatalogSearch matches name, brand, description, or any variant SKU.
// EXISTS keeps one row per product when several SKUs match.
func (f *productFilter) addCatalogSearch(search string) {
	if search == "" {
		return
	}
	f.add(`(p.name ILIKE $%[1]d ESCAPE '\'
		OR p.brand ILIKE $%[1]d ESCAPE '\'
		OR p.description ILIKE $%[1]d ESCAPE '\'
		OR EXISTS (
			SELECT 1 FROM product_variants pv_sku
			WHERE pv_sku.product_id = p.id AND pv_sku.sku ILIKE $%[1]d ESCAPE '\'
		))`, likeContainsPattern(search))
}

func (f *productFilter) addBrand(brand string) {
	if brand == "" {
		return
	}
	f.add(brandKeySQL+` = LOWER($%d::text)`, brand)
}

// addSearch matches name or brand only, as the admin list specifies.
func (f *productFilter) addSearch(search string) {
	if search == "" {
		return
	}
	f.add(`(p.name ILIKE $%[1]d ESCAPE '\' OR p.brand ILIKE $%[1]d ESCAPE '\')`, likeContainsPattern(search))
}

func (f *productFilter) addCategory(category string) {
	if category == "" {
		return
	}
	if id, err := uuid.Parse(category); err == nil {
		f.add("p.category_id = $%d", id)
		return
	}
	f.add("c.slug = $%d", strings.ToLower(category))
}

func (f *productFilter) whereSQL() string {
	if len(f.where) == 0 {
		return "TRUE"
	}
	return strings.Join(f.where, " AND ")
}

// listProductPage counts and reads one page with the same filter so totals stay consistent.
// orderSQL must come from a fixed allow list.
func (r *catalogRepository) listProductPage(
	ctx context.Context,
	filter *productFilter,
	orderSQL string,
	page, pageSize int,
) ([]entity.ProductListItem, int64, error) {
	pagination := response.NormalizePagination(page, pageSize)
	whereSQL := filter.whereSQL()

	countSQL := `SELECT COUNT(*) FROM products p INNER JOIN categories c ON c.id = p.category_id WHERE ` + whereSQL
	var total int64
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, countSQL, filter.args...).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count products", err)
	}

	items := make([]entity.ProductListItem, 0)
	// Comparing in page units avoids an overflowing OFFSET for absurd page numbers.
	if int64(pagination.Page-1) > total/int64(pagination.PageSize) {
		return items, total, nil
	}

	listArgs := append(append([]any{}, filter.args...), pagination.PageSize, pagination.Offset())
	listSQL := fmt.Sprintf(`%s WHERE %s ORDER BY %s, p.id ASC LIMIT $%d OFFSET $%d`,
		productListSelectSQL, whereSQL, orderSQL, len(filter.args)+1, len(filter.args)+2)

	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list products", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item entity.ProductListItem
		if err := rows.Scan(
			&item.ID, &item.CategoryID, &item.CategorySlug, &item.CategoryName,
			&item.Name, &item.Slug, &item.Brand, &item.Description, &item.BasePrice,
			&item.MinPrice, &item.MaxPrice, &item.TotalStock,
			&item.AvailableSizeCount, &item.LowStockSizeCount,
			&item.PrimaryImage, &item.IsActive, &item.CreatedAt,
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
