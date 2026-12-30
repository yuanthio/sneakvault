package dto

// UpsertCategoryRequest creates or updates a category.
type UpsertCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

// UpsertProductRequest creates or updates a product.
type UpsertProductRequest struct {
	CategoryID  string `json:"category_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Brand       string `json:"brand" binding:"required"`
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
