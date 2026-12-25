package contracts

import (
	"context"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/entity"
)

// CheckoutCoupon prices, redeems, and restores coupons for order checkout.
// Redeem and RestoreOrder must run inside the same database transaction as the order change.
type CheckoutCoupon interface {
	Quote(ctx context.Context, userID uuid.UUID, code string, itemsSubtotal int64) (entity.AppliedCoupon, error)
	Redeem(ctx context.Context, userID, orderID uuid.UUID, code string, itemsSubtotal int64) (entity.AppliedCoupon, error)
	RestoreOrder(ctx context.Context, orderID uuid.UUID) error
}

// CouponRestorer returns a redeemed coupon when an unpaid order is cancelled, expired, or failed.
type CouponRestorer interface {
	RestoreOrder(ctx context.Context, orderID uuid.UUID) error
}
