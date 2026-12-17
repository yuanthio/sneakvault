DELETE FROM product_variants
WHERE sku IN (
    'VRP-40', 'VRP-41', 'VRP-42', 'VRP-43',
    'CCL-40', 'CCL-41', 'CCL-42',
    'HA-42', 'HA-43', 'HA-44'
);

DELETE FROM product_images
WHERE id IN (
    '33333333-3333-3333-3333-333333333301',
    '33333333-3333-3333-3333-333333333302',
    '33333333-3333-3333-3333-333333333303',
    '33333333-3333-3333-3333-333333333304'
);

DELETE FROM products
WHERE slug IN ('vault-runner-pro', 'court-classic-low', 'hoop-apex');

DELETE FROM categories
WHERE slug IN ('running', 'sneakers', 'casual', 'basketball', 'training');
