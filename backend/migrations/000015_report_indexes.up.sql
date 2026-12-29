CREATE INDEX IF NOT EXISTS idx_orders_status_paid_at
    ON orders (status, paid_at);
