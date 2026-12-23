DELETE FROM product_images
WHERE id IN (
    SELECT md5('sneakvault-gallery:' || p.slug || ':' || slot)::uuid
    FROM products p
    CROSS JOIN (VALUES (1), (2), (3)) AS v(slot)
);
