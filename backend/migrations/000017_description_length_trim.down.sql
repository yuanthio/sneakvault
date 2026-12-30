ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_description_length;

ALTER TABLE products
    ADD CONSTRAINT products_description_length
    CHECK (char_length(btrim(description)) BETWEEN 20 AND 2000);
