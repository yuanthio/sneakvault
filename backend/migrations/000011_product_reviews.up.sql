CREATE TABLE IF NOT EXISTS product_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment TEXT NOT NULL DEFAULT '',
    is_hidden BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_product_reviews_user_product UNIQUE (user_id, product_id),
    CONSTRAINT chk_product_reviews_comment_len CHECK (char_length(comment) <= 500)
);

CREATE INDEX IF NOT EXISTS idx_product_reviews_product_visible
    ON product_reviews (product_id, created_at DESC, id DESC)
    WHERE is_hidden = FALSE;

CREATE INDEX IF NOT EXISTS idx_product_reviews_created
    ON product_reviews (created_at DESC, id DESC);
