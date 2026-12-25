ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS items_subtotal BIGINT,
    ADD COLUMN IF NOT EXISTS shipping_fee BIGINT;

-- Historical orders were charged as product subtotal only.
UPDATE orders
SET items_subtotal = total_amount,
    shipping_fee = 0
WHERE items_subtotal IS NULL
   OR shipping_fee IS NULL;

ALTER TABLE orders
    ALTER COLUMN items_subtotal SET NOT NULL,
    ALTER COLUMN shipping_fee SET NOT NULL;

ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS chk_orders_items_subtotal,
    DROP CONSTRAINT IF EXISTS chk_orders_shipping_fee;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_items_subtotal CHECK (items_subtotal >= 0),
    ADD CONSTRAINT chk_orders_shipping_fee CHECK (shipping_fee >= 0);

CREATE TABLE IF NOT EXISTS shipping_rates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city TEXT NOT NULL,
    fee BIGINT NOT NULL CHECK (fee >= 0),
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_shipping_rates_city_not_blank CHECK (char_length(btrim(city)) > 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_shipping_rates_city_ci
    ON shipping_rates (LOWER(REGEXP_REPLACE(BTRIM(city), '\s+', ' ', 'g')));

CREATE UNIQUE INDEX IF NOT EXISTS uq_shipping_rates_one_default
    ON shipping_rates (is_default)
    WHERE is_default = TRUE;

INSERT INTO shipping_rates (city, fee, is_default)
SELECT 'Default', 20000, TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM shipping_rates WHERE is_default = TRUE
);
