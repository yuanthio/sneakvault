ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS chk_orders_total_breakdown;

ALTER TABLE orders
    ADD CONSTRAINT chk_orders_total_breakdown
    CHECK (total_amount = items_subtotal + shipping_fee);
