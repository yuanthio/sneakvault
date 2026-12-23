-- Give every product a four-photo gallery so the product page has alternate views.
-- Unsplash products reuse their own primary photo with different crops.
-- Other products receive catalog shoe photos.

WITH primary_image AS (
    SELECT DISTINCT ON (p.id)
        p.id AS product_id,
        p.slug,
        split_part(i.image_url, '?', 1) AS base_url,
        i.image_url LIKE 'https://images.unsplash.com/%' AS is_unsplash
    FROM products p
    JOIN product_images i ON i.product_id = p.id
    ORDER BY p.id, i.is_primary DESC, i.sort_order ASC
),
existing AS (
    SELECT product_id, COUNT(*) AS image_count, COALESCE(MAX(sort_order), 0) AS max_sort
    FROM product_images
    GROUP BY product_id
),
variants AS (
    SELECT *
    FROM (VALUES
        (1, '?w=800&h=1000&fit=crop&crop=focalpoint&fp-x=0.2&fp-y=0.5&fp-z=1.5', 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=800&h=1000&fit=crop'),
        (2, '?w=800&h=1000&fit=crop&crop=focalpoint&fp-x=0.8&fp-y=0.45&fp-z=1.6', 'https://images.unsplash.com/photo-1606107557195-0e29a4b5b4aa?w=800&h=1000&fit=crop'),
        (3, '?w=800&h=1000&fit=crop&crop=focalpoint&fp-x=0.45&fp-y=0.75&fp-z=1.8', 'https://images.unsplash.com/photo-1525966222134-fcfa99b8ae77?w=800&h=1000&fit=crop')
    ) AS v(slot, crop, fallback_url)
),
gallery AS (
    SELECT
        md5('sneakvault-gallery:' || pi.slug || ':' || v.slot)::uuid AS id,
        pi.product_id,
        CASE
            WHEN pi.is_unsplash THEN pi.base_url || v.crop
            ELSE v.fallback_url
        END AS image_url,
        e.max_sort + v.slot AS sort_order,
        e.image_count,
        v.slot
    FROM primary_image pi
    JOIN existing e ON e.product_id = pi.product_id
    CROSS JOIN variants v
)
INSERT INTO product_images (id, product_id, image_url, is_primary, sort_order)
SELECT g.id, g.product_id, g.image_url, FALSE, g.sort_order
FROM gallery g
WHERE g.image_count + g.slot <= 4
  AND NOT EXISTS (
      SELECT 1
      FROM product_images existing_image
      WHERE existing_image.product_id = g.product_id
        AND existing_image.image_url = g.image_url
  )
ON CONFLICT (id) DO NOTHING;
