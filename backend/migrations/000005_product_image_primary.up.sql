-- Keep a single primary photo if older rows already have duplicates.
WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY product_id
            ORDER BY sort_order ASC, id ASC
        ) AS rn
    FROM product_images
    WHERE is_primary = TRUE
)
UPDATE product_images
SET is_primary = FALSE
WHERE id IN (SELECT id FROM ranked WHERE rn > 1);

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_images_one_primary
    ON product_images (product_id)
    WHERE is_primary = TRUE;
