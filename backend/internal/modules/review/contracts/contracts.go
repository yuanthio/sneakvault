package contracts

import (
	"context"

	"github.com/google/uuid"
)

// OwnedPurchase is the order identity used to authorize a review.
type OwnedPurchase struct {
	ID     uuid.UUID
	Status string
}

// ActiveProductReader looks up catalog products that are active in a storefront category.
// Hidden products are reported as missing.
type ActiveProductReader interface {
	FindActiveProductIDBySlug(ctx context.Context, slug string) (uuid.UUID, error)
	ProductExistsActive(ctx context.Context, productID uuid.UUID) (bool, error)
}

// DeliveredPurchaseReader verifies that a member owns an order containing a product.
type DeliveredPurchaseReader interface {
	FindOwnedOrderByNumber(ctx context.Context, userID uuid.UUID, orderNumber string) (*OwnedPurchase, error)
	OrderContainsProduct(ctx context.Context, orderID, productID uuid.UUID) (bool, error)
}
