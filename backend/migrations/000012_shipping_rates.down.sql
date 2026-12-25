DROP INDEX IF EXISTS uq_shipping_rates_one_default;
DROP INDEX IF EXISTS uq_shipping_rates_city_ci;
DROP TABLE IF EXISTS shipping_rates;

ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS chk_orders_shipping_fee,
    DROP CONSTRAINT IF EXISTS chk_orders_items_subtotal;

ALTER TABLE orders
    DROP COLUMN IF EXISTS shipping_fee,
    DROP COLUMN IF EXISTS items_subtotal;
