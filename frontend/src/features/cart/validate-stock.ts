import { getProductBySlug } from "@/features/catalog/api";

import type { CartItem } from "./types";
import { cartStoreHelpers } from "./store";

/**
 * Re-fetches catalog detail for each distinct slug and clamps/removes cart lines
 * against live variant stock and prices (display only until checkout).
 */
export async function validateCartAgainstCatalog(items: CartItem[]): Promise<{
  items: CartItem[];
  removedCount: number;
  adjustedCount: number;
}> {
  if (items.length === 0) {
    return { items: [], removedCount: 0, adjustedCount: 0 };
  }

  const slugs = [...new Set(items.map((item) => item.product_slug))];
  const products = await Promise.all(
    slugs.map(async (slug) => {
      try {
        return await getProductBySlug(slug);
      } catch {
        return null;
      }
    }),
  );
  const bySlug = new Map(slugs.map((slug, index) => [slug, products[index]]));

  let removedCount = 0;
  let adjustedCount = 0;
  const next: CartItem[] = [];

  for (const item of items) {
    const product = bySlug.get(item.product_slug);
    if (!product) {
      removedCount += 1;
      continue;
    }
    const variant = product.variants.find((row) => row.id === item.product_variant_id);
    if (!variant || !variant.available || variant.stock < 1) {
      removedCount += 1;
      continue;
    }

    const quantity = cartStoreHelpers.clampQuantity(item.quantity, variant.stock);
    if (quantity < 1) {
      removedCount += 1;
      continue;
    }
    if (quantity !== item.quantity || variant.price !== item.unit_price || variant.stock !== item.stock) {
      adjustedCount += 1;
    }

    const primary = product.images.find((image) => image.is_primary) ?? product.images[0];
    next.push({
      ...item,
      product_name: product.name,
      product_slug: product.slug,
      size: variant.size,
      sku: variant.sku,
      unit_price: variant.price,
      stock: variant.stock,
      quantity,
      image_url: primary?.image_url || item.image_url,
    });
  }

  return { items: next, removedCount, adjustedCount };
}
