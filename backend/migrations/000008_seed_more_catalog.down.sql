DELETE FROM product_variants
WHERE product_id IN (SELECT id FROM products WHERE slug IN ('ridge-tempo', 'harbor-mile', 'ember-stride', 'summit-trail', 'night-pace', 'canvas-drift', 'metro-low', 'atlas-court', 'pulse-street', 'linen-walk', 'cedar-slip', 'oak-canvas', 'dune-loafer', 'field-walker', 'rim-guard', 'baseline-high', 'pivot-lock', 'fastbreak-mid', 'iron-tempo', 'forge-cross', 'core-lift'));

DELETE FROM product_images
WHERE product_id IN (SELECT id FROM products WHERE slug IN ('ridge-tempo', 'harbor-mile', 'ember-stride', 'summit-trail', 'night-pace', 'canvas-drift', 'metro-low', 'atlas-court', 'pulse-street', 'linen-walk', 'cedar-slip', 'oak-canvas', 'dune-loafer', 'field-walker', 'rim-guard', 'baseline-high', 'pivot-lock', 'fastbreak-mid', 'iron-tempo', 'forge-cross', 'core-lift'));

DELETE FROM products
WHERE slug IN ('ridge-tempo', 'harbor-mile', 'ember-stride', 'summit-trail', 'night-pace', 'canvas-drift', 'metro-low', 'atlas-court', 'pulse-street', 'linen-walk', 'cedar-slip', 'oak-canvas', 'dune-loafer', 'field-walker', 'rim-guard', 'baseline-high', 'pivot-lock', 'fastbreak-mid', 'iron-tempo', 'forge-cross', 'core-lift');