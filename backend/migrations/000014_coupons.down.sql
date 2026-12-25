DROP TABLE IF EXISTS coupon_redemptions;

ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS chk_orders_total_breakdown,
    DROP CONSTRAINT IF EXISTS chk_orders_discount_amount,
    DROP CONSTRAINT IF EXISTS chk_orders_coupon_discount;

ALTER TABLE orders
    DROP COLUMN IF EXISTS coupon_code,
    DROP COLUMN IF EXISTS discount_amount;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_total_breakdown
        CHECK (total_amount = items_subtotal + shipping_fee);

DROP TABLE IF EXISTS coupons;
