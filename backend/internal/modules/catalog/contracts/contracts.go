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
