-- Count description length the same way application writes do:
-- trim Unicode whitespace, then count characters (not UTF-16 code units).
ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_description_length;

ALTER TABLE products
    ADD CONSTRAINT products_description_length
    CHECK (
        char_length(regexp_replace(description, '^[[:space:]]+|[[:space:]]+$', '', 'g')) BETWEEN 20 AND 2000
    );
