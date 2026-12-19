package contracts

import (
	"context"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
)

// VariantReader exposes variant lookups for the order module.
type VariantReader interface {
	GetVariantByID(ctx context.Context, variantID uuid.UUID) (*entity.ProductVariant, error)
	GetVariantSellable(ctx context.Context, variantID uuid.UUID) (*SellableVariant, error)
}

// StockReserver reserves or restores size-level stock under row locks.
// Implementations must run inside a DB transaction when called from checkout.
type StockReserver interface {
	ReserveStock(ctx context.Context, variantID uuid.UUID, quantity int) error
	ReleaseStock(ctx context.Context, variantID uuid.UUID, quantity int) error
}

// InventoryReader exposes catalog counts and low-stock rows for the admin dashboard.
type InventoryReader interface {
	CountProducts(ctx context.Context) (int64, error)
	ListLowStockVariants(ctx context.Context, maxStock int) ([]LowStockVariant, error)
}

// LowStockVariant is a size-level stock row used by the admin dashboard.
type LowStockVariant struct {
	ProductID   uuid.UUID
	ProductName string
	ProductSlug string
	VariantID   uuid.UUID
	Size        string
	SKU         string
	Stock       int
}

// SellableVariant carries the fields order/checkout needs without leaking SQL.
type SellableVariant struct {
	Variant     entity.ProductVariant
	ProductID   uuid.UUID
	ProductName string
	ProductSlug string
	Brand       string
	UnitPrice   int64
	IsActive    bool
}
