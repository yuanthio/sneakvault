package dto

// CategoryResponse is the public category payload.
type CategoryResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

// BrandResponse is one public brand filter option.
type BrandResponse struct {
	// Pass this value as the brand filter on GET /products.
	Name string `json:"name"`
	// Number of active storefront products of this brand.
	ProductCount int64 `json:"product_count"`
}

// ProductListItemResponse is a catalog card payload.
type ProductListItemResponse struct {
	ID           string `json:"id"`
	CategoryID   string `json:"category_id"`
	CategorySlug string `json:"category_slug"`
	CategoryName string `json:"category_name"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Brand        string `json:"brand"`
	Description  string `json:"description"`
	BasePrice    int64  `json:"base_price"`
	MinPrice     int64  `json:"min_price"`
	MaxPrice     int64  `json:"max_price"`
	TotalStock   int    `json:"total_stock"`
	// Number of sizes with stock greater than 0.
	AvailableSizeCount int `json:"available_size_count"`
	// Number of sizes with stock between 1 and 3.
	LowStockSizeCount int    `json:"low_stock_size_count"`
	PrimaryImage      string `json:"primary_image"`
	CreatedAt         string `json:"created_at"`
}

// ProductImageResponse is a gallery image payload.
type ProductImageResponse struct {
	ID        string `json:"id"`
	ImageURL  string `json:"image_url"`
	IsPrimary bool   `json:"is_primary"`
	SortOrder int    `json:"sort_order"`
}

// ProductVariantResponse is a size/stock row for the detail page.
type ProductVariantResponse struct {
	ID        string `json:"id"`
	Size      string `json:"size"`
	SKU       string `json:"sku"`
	Price     int64  `json:"price"`
	Stock     int    `json:"stock"`
	Available bool   `json:"available"`
}

// ProductDetailResponse is the full product detail payload.
type ProductDetailResponse struct {
	ID           string                   `json:"id"`
	CategoryID   string                   `json:"category_id"`
	CategorySlug string                   `json:"category_slug"`
	CategoryName string                   `json:"category_name"`
	Name         string                   `json:"name"`
	Slug         string                   `json:"slug"`
	Brand        string                   `json:"brand"`
	Description  string                   `json:"description"`
	BasePrice    int64                    `json:"base_price"`
	MinPrice     int64                    `json:"min_price"`
	MaxPrice     int64                    `json:"max_price"`
	TotalStock   int                      `json:"total_stock"`
	Images       []ProductImageResponse   `json:"images"`
	Variants     []ProductVariantResponse `json:"variants"`
	CreatedAt    string                   `json:"created_at"`
	UpdatedAt    string                   `json:"updated_at"`
}

// ListProductsQuery holds validated list filters from the query string.
type ListProductsQuery struct {
	Page     int
	PageSize int
	Search   string
	Category string // slug or UUID
	Brand    string // exact brand name, case-insensitive
	Size     string
	MinPrice *int64
	MaxPrice *int64
	InStock  *bool
	Sort     string // newest | price_asc | price_desc
}
