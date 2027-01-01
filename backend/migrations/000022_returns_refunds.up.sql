-- Phase 23: returns, size exchanges, and refunds.
-- delivered_at starts the 7-day return window. Existing delivered orders use updated_at.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMPTZ;

UPDATE orders
SET delivered_at = updated_at
WHERE status = 'DELIVERED'
  AND delivered_at IS NULL;

CREATE TABLE IF NOT EXISTS return_requests (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders (id),
    user_id UUID NOT NULL REFERENCES users (id),
    type TEXT NOT NULL CHECK (type IN ('RETURN', 'EXCHANGE')),
    reason TEXT NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 500),
    status TEXT NOT NULL CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'COMPLETED')),
    admin_note TEXT,
    decided_by UUID REFERENCES users (id),
    decided_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_return_requests_order_id
    ON return_requests (order_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_return_requests_user_id
    ON return_requests (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_return_requests_status_created
    ON return_requests (status, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS return_request_items (
    id UUID PRIMARY KEY,
    return_request_id UUID NOT NULL REFERENCES return_requests (id),
    order_item_id UUID NOT NULL REFERENCES order_items (id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    exchange_variant_id UUID REFERENCES product_variants (id),
    exchange_size_snapshot TEXT,
    is_resellable BOOLEAN,
    refund_amount BIGINT NOT NULL DEFAULT 0 CHECK (refund_amount >= 0),
    UNIQUE (return_request_id, order_item_id)
);

CREATE INDEX IF NOT EXISTS idx_return_request_items_order_item
    ON return_request_items (order_item_id);

CREATE TABLE IF NOT EXISTS refunds (
    id UUID PRIMARY KEY,
    return_request_id UUID NOT NULL UNIQUE REFERENCES return_requests (id),
    order_id UUID NOT NULL REFERENCES orders (id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    method TEXT NOT NULL CHECK (method IN ('MIDTRANS', 'MANUAL')),
    status TEXT NOT NULL CHECK (status IN ('PROCESSING', 'AWAITING_MANUAL', 'FAILED', 'SUCCEEDED')),
    refund_key TEXT UNIQUE,
    -- First use of the current refund_key. Midtrans accepts the same key for at most 7 days.
    refund_key_issued_at TIMESTAMPTZ,
    manual_reference TEXT,
    failure_reason TEXT,
    processed_by UUID REFERENCES users (id),
    refunded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refunds_order_id
    ON refunds (order_id);

CREATE INDEX IF NOT EXISTS idx_refunds_processing
    ON refunds (updated_at, id)
    WHERE method = 'MIDTRANS' AND status = 'PROCESSING';

CREATE INDEX IF NOT EXISTS idx_refunds_succeeded_at
    ON refunds (refunded_at)
    WHERE status = 'SUCCEEDED';
