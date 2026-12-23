CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN (
        'ORDER_PAID',
        'ORDER_CANCELLED',
        'ORDER_EXPIRED',
        'ORDER_FAILED',
        'ORDER_PROCESSING',
        'ORDER_SHIPPED',
        'ORDER_DELIVERED'
    )),
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    order_number TEXT,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_created
    ON notifications(user_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_notifications_user_unread
    ON notifications(user_id)
    WHERE read_at IS NULL;

-- One notification per order status so repeated webhooks cannot duplicate it.
CREATE UNIQUE INDEX IF NOT EXISTS uq_notifications_user_order_type
    ON notifications(user_id, order_number, type)
    WHERE order_number IS NOT NULL;
