-- Sample catalog data for local/demo environments (idempotent via slug/sku).

INSERT INTO categories (id, name, slug, description)
VALUES
    ('11111111-1111-1111-1111-111111111101', 'Running', 'running', 'Road and trail running footwear'),
    ('11111111-1111-1111-1111-111111111102', 'Sneakers', 'sneakers', 'Everyday lifestyle sneakers'),
    ('11111111-1111-1111-1111-111111111103', 'Casual', 'casual', 'Casual walkers and slip-ons'),
    ('11111111-1111-1111-1111-111111111104', 'Basketball', 'basketball', 'Court performance shoes'),
    ('11111111-1111-1111-1111-111111111105', 'Training', 'training', 'Gym and cross-training shoes')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO products (id, category_id, name, slug, brand, description, base_price, is_active)
VALUES
    (
        '22222222-2222-2222-2222-222222222201',
        '11111111-1111-1111-1111-111111111101',
        'Vault Runner Pro',
        'vault-runner-pro',
        'SneakVault',
        'Lightweight daily trainer with responsive cushioning.',
        1499000,
        TRUE
    ),
    (
        '22222222-2222-2222-2222-222222222202',
        '11111111-1111-1111-1111-111111111102',
        'Court Classic Low',
        'court-classic-low',
        'SneakVault',
        'Clean low-top silhouette for everyday wear.',
        1299000,
        TRUE
    ),
    (
        '22222222-2222-2222-2222-222222222203',
        '11111111-1111-1111-1111-111111111104',
        'Hoop Apex',
        'hoop-apex',
        'Apex Lab',
        'Supportive basketball shoe built for quick cuts.',
        1899000,
        TRUE
    )
ON CONFLICT (slug) DO NOTHING;

INSERT INTO product_images (id, product_id, image_url, is_primary, sort_order)
VALUES
    ('33333333-3333-3333-3333-333333333301', '22222222-2222-2222-2222-222222222201', 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=800', TRUE, 0),
    ('33333333-3333-3333-3333-333333333302', '22222222-2222-2222-2222-222222222201', 'https://images.unsplash.com/photo-1606107557195-0e29a4b5b4aa?w=800', FALSE, 1),
    ('33333333-3333-3333-3333-333333333303', '22222222-2222-2222-2222-222222222202', 'https://images.unsplash.com/photo-1525966222134-fcfa99b8ae77?w=800', TRUE, 0),
    ('33333333-3333-3333-3333-333333333304', '22222222-2222-2222-2222-222222222203', 'https://images.unsplash.com/photo-1556906781-9a412961c28c?w=800', TRUE, 0)
ON CONFLICT (id) DO NOTHING;

INSERT INTO product_variants (id, product_id, size, sku, price_override, stock)
VALUES
    ('44444444-4444-4444-4444-444444444401', '22222222-2222-2222-2222-222222222201', '40', 'VRP-40', NULL, 5),
    ('44444444-4444-4444-4444-444444444402', '22222222-2222-2222-2222-222222222201', '41', 'VRP-41', NULL, 8),
    ('44444444-4444-4444-4444-444444444403', '22222222-2222-2222-2222-222222222201', '42', 'VRP-42', 1599000, 3),
    ('44444444-4444-4444-4444-444444444404', '22222222-2222-2222-2222-222222222201', '43', 'VRP-43', NULL, 0),
    ('44444444-4444-4444-4444-444444444405', '22222222-2222-2222-2222-222222222202', '40', 'CCL-40', NULL, 6),
    ('44444444-4444-4444-4444-444444444406', '22222222-2222-2222-2222-222222222202', '41', 'CCL-41', NULL, 4),
    ('44444444-4444-4444-4444-444444444407', '22222222-2222-2222-2222-222222222202', '42', 'CCL-42', NULL, 2),
    ('44444444-4444-4444-4444-444444444408', '22222222-2222-2222-2222-222222222203', '42', 'HA-42', NULL, 7),
    ('44444444-4444-4444-4444-444444444409', '22222222-2222-2222-2222-222222222203', '43', 'HA-43', 1999000, 1),
    ('44444444-4444-4444-4444-444444444410', '22222222-2222-2222-2222-222222222203', '44', 'HA-44', NULL, 0)
ON CONFLICT (sku) DO NOTHING;
