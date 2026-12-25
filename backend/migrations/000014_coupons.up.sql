CREATE TABLE IF NOT EXISTS coupons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL,
    discount_type TEXT NOT NULL,
    discount_value BIGINT NOT NULL,
    min_subtotal BIGINT NOT NULL DEFAULT 0,
    max_discount BIGINT,
    usage_limit INTEGER,
    per_user_limit INTEGER NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_coupons_code_not_blank CHECK (char_length(btrim(code)) > 0),
    CONSTRAINT chk_coupons_discount_type CHECK (discount_type IN ('PERCENT', 'FIXED')),
    CONSTRAINT chk_coupons_discount_value CHECK (discount_value > 0),
    CONSTRAINT chk_coupons_percent_value CHECK (discount_type <> 'PERCENT' OR discount_value <= 100),
    CONSTRAINT chk_coupons_min_subtotal CHECK (min_subtotal >= 0),
    CONSTRAINT chk_coupons_max_discount CHECK (max_discount IS NULL OR max_discount > 0),
    CONSTRAINT chk_coupons_usage_limit CHECK (usage_limit IS NULL OR usage_limit >= 1),
    CONSTRAINT chk_coupons_per_user_limit CHECK (per_user_limit >= 1),
    CONSTRAINT chk_coupons_window CHECK (ends_at > starts_at)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_coupons_code_ci
    ON coupons (UPPER(code));

CREATE INDEX IF NOT EXISTS idx_coupons_active_window
    ON coupons (is_active, starts_at, ends_at);

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS discount_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS coupon_code TEXT;

ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS chk_orders_total_breakdown,
    DROP CONSTRAINT IF EXISTS chk_orders_discount_amount,
    DROP CONSTRAINT IF EXISTS chk_orders_coupon_discount;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_discount_amount
        CHECK (discount_amount >= 0 AND discount_amount <= items_subtotal),
    ADD CONSTRAINT chk_orders_coupon_discount
        CHECK (
            (coupon_code IS NULL AND discount_amount = 0)
            OR (coupon_code IS NOT NULL AND discount_amount > 0)
        ),
    ADD CONSTRAINT chk_orders_total_breakdown
        CHECK (total_amount = items_subtotal - discount_amount + shipping_fee);

CREATE TABLE IF NOT EXISTS coupon_redemptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coupon_id UUID NOT NULL REFERENCES coupons (id),
    user_id UUID NOT NULL REFERENCES users (id),
    order_id UUID NOT NULL UNIQUE REFERENCES orders (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_coupon_redemptions_coupon_id
    ON coupon_redemptions (coupon_id);

CREATE INDEX IF NOT EXISTS idx_coupon_redemptions_coupon_user
    ON coupon_redemptions (coupon_id, user_id);
