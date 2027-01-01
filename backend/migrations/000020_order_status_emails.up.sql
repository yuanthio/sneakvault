-- Records one order-status email attempt so webhook retries cannot send twice.
CREATE TABLE IF NOT EXISTS order_status_emails (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status TEXT NOT NULL CHECK (status IN (
        'PAID',
        'CANCELLED',
        'EXPIRED',
        'FAILED',
        'SHIPPED',
        'DELIVERED'
    )),
    claimed_at TIMESTAMPTZ,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_order_status_emails_order_status UNIQUE (order_id, status)
);

CREATE INDEX IF NOT EXISTS idx_order_status_emails_unsent
    ON order_status_emails (order_id)
    WHERE sent_at IS NULL;
