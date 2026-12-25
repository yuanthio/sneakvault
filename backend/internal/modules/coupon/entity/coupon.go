package entity

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	TypePercent = "PERCENT"
	TypeFixed   = "FIXED"

	MinCodeLen = 3
	MaxCodeLen = 40

	MaxMoney        int64 = 500_000_000
	MaxUsageLimit         = 1_000_000
	MaxPerUserLimit       = 1_000
)

// Coupon is an admin-defined checkout discount.
type Coupon struct {
	ID            uuid.UUID
	Code          string
	DiscountType  string
	DiscountValue int64
	MinSubtotal   int64
	MaxDiscount   *int64
	UsageLimit    *int
	PerUserLimit  int
	StartsAt      time.Time
	EndsAt        time.Time
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Redemption records one successful coupon use on an order.
type Redemption struct {
	ID        uuid.UUID
	CouponID  uuid.UUID
	UserID    uuid.UUID
	OrderID   uuid.UUID
	CreatedAt time.Time
}

// AppliedCoupon is the server-side discount accepted for a checkout.
type AppliedCoupon struct {
	CouponID       uuid.UUID
	Code           string
	DiscountAmount int64
}

// NormalizeCode trims and uppercases a coupon code for case-insensitive matching.
func NormalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// ValidCode reports whether the normalized code is 3–40 letters, digits, hyphen, or underscore.
func ValidCode(code string) bool {
	normalized := NormalizeCode(code)
	if len(normalized) < MinCodeLen || len(normalized) > MaxCodeLen {
		return false
	}
	for _, r := range normalized {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

// ValidDiscountType reports whether discountType is PERCENT or FIXED.
func ValidDiscountType(discountType string) bool {
	return discountType == TypePercent || discountType == TypeFixed
}

// DiscountAmount computes the IDR discount from the product subtotal only.
// Shipping is never included. The result is capped by max_discount and items_subtotal.
func DiscountAmount(coupon Coupon, itemsSubtotal int64) (int64, bool) {
	if itemsSubtotal <= 0 || coupon.DiscountValue <= 0 {
		return 0, false
	}

	var raw int64
	switch coupon.DiscountType {
	case TypePercent:
		if coupon.DiscountValue > 100 {
			return 0, false
		}
		if itemsSubtotal > (1<<63-1)/coupon.DiscountValue {
			return 0, false
		}
		raw = itemsSubtotal * coupon.DiscountValue / 100
	case TypeFixed:
		raw = coupon.DiscountValue
	default:
		return 0, false
	}

	if coupon.MaxDiscount != nil {
		if *coupon.MaxDiscount <= 0 {
			return 0, false
		}
		if raw > *coupon.MaxDiscount {
			raw = *coupon.MaxDiscount
		}
	}
	if raw > itemsSubtotal {
		raw = itemsSubtotal
	}
	if raw <= 0 {
		return 0, false
	}
	return raw, true
}

// WindowOpen reports whether now is inside the inclusive coupon validity window.
func (c Coupon) WindowOpen(now time.Time) bool {
	return !now.Before(c.StartsAt) && !now.After(c.EndsAt)
}
