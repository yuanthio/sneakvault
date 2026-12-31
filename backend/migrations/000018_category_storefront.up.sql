ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS is_storefront BOOLEAN NOT NULL DEFAULT TRUE;

-- Hide leftover test categories. The patterns mirror the deny list the storefront
-- used before this flag existed, applied to both the slug and the normalized name.
WITH normalized AS (
    SELECT
        c.id,
        BTRIM(REGEXP_REPLACE(LOWER(candidate.value), '[^a-z0-9]+', '-', 'g'), '-') AS value
    FROM categories c
    CROSS JOIN LATERAL (VALUES (c.slug), (c.name)) AS candidate(value)
)
UPDATE categories
SET is_storefront = FALSE
WHERE id IN (
    SELECT id
    FROM normalized
    WHERE value ~ '^(race-cat|coupon-race|preview-cat)-[0-9a-f]{8}$'
       OR value ~ '^((cat|category|kategori)-)?(test|tests|testing|tes|dummy)(-(cat|category|kategori))?(-?[0-9]+)?$'
);
