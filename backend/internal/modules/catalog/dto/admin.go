package dto

// UpsertCategoryRequest creates or updates a category.
type UpsertCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	// Optional. Defaults to true on create and keeps the stored value on update.
	IsStorefront *bool `json:"is_storefront"`
}

// AdminCategoryResponse includes the storefront flag for store management.
type AdminCategoryResponse struct {
	CategoryResponse
	IsStorefront bool `json:"is_storefront"`
}

// AdminListProductsQuery holds admin list filters from the query string.
type AdminListProductsQuery struct {
	Page     int
	PageSize int
	Search   string
	Category string // slug or UUID
	IsActive *bool
}

// UpsertProductRequest creates or updates a product.
type UpsertProductRequest struct {
	CategoryID  string `json:"category_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Brand       string `json:"brand" binding:"required" maxLength:"100"`
	Description string `json:"description" binding:"required"`
	BasePrice   int64  `json:"base_price" binding:"required"`
	IsActive    *bool  `json:"is_active"`
}

// UpsertVariantRequest creates or updates a size variant.
type UpsertVariantRequest struct {
	Size          string `json:"size" binding:"required"`
	SKU           string `json:"sku" binding:"required"`
	PriceOverride *int64 `json:"price_override"`
	Stock         int    `json:"stock"`
}

// AdminProductListItem includes inactive products for store management.
type AdminProductListItem struct {
	ProductListItemResponse
	IsActive bool `json:"is_active"`
}
