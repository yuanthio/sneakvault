package entity

import (
	"time"

	"github.com/google/uuid"
)

// LowStockThreshold is the highest stock level at which a size counts as running low.
const LowStockThreshold = 3

// Product is a sellable shoe model (size variants live separately).
type Product struct {
	ID          uuid.UUID
	CategoryID  uuid.UUID
	Name        string
	Slug        string
	Brand       string
	Description string
	BasePrice   int64
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProductImage is a gallery asset URL for a product.
type ProductImage struct {
	ID        uuid.UUID
	ProductID uuid.UUID
	ImageURL  string
	IsPrimary bool
	SortOrder int
}

// ProductVariant is a size/SKU/stock row for a product.
type ProductVariant struct {
	ID            uuid.UUID
	ProductID     uuid.UUID
	Size          string
	SKU           string
	PriceOverride *int64
	Stock         int
	UpdatedAt     time.Time
}

// EffectivePrice returns the sell price for this variant.
func (v ProductVariant) EffectivePrice(basePrice int64) int64 {
	if v.PriceOverride != nil {
		return *v.PriceOverride
	}
	return basePrice
}

// ProductDetail aggregates product data for the detail endpoint.
type ProductDetail struct {
	Product    Product
	Category   Category
	Images     []ProductImage
	Variants   []ProductVariant
	MinPrice   int64
	MaxPrice   int64
	TotalStock int
}

// IsOnStorefront reports whether shoppers may see, save, review, or buy the product.
func (d ProductDetail) IsOnStorefront() bool {
	return d.Product.IsActive && d.Category.IsStorefront
}

// ProductListItem is a catalog card projection.
type ProductListItem struct {
	ID                 uuid.UUID
	CategoryID         uuid.UUID
	CategorySlug       string
	CategoryName       string
	Name               string
	Slug               string
	Brand              string
	Description        string
	BasePrice          int64
	MinPrice           int64
	MaxPrice           int64
	TotalStock         int
	AvailableSizeCount int
	LowStockSizeCount  int
	PrimaryImage       string
	IsActive           bool
	CreatedAt          time.Time
}
