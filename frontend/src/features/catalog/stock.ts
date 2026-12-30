// total_stock sums every size, so a product with five pairs left usually has
// only one or two sizes still available.
export const LOW_PRODUCT_STOCK_THRESHOLD = 5;

export type ProductStockStatus = {
  level: "sold_out" | "low" | "available";
  count: number;
  label: string;
};

/** Returns whole remaining pairs, or null when the value is not a usable stock count. */
export function normalizeStock(totalStock: unknown): number | null {
  if (typeof totalStock !== "number" || !Number.isFinite(totalStock)) {
    return null;
  }
  return Math.max(0, Math.floor(totalStock));
}

export function hasStock(totalStock: unknown): boolean {
  return (normalizeStock(totalStock) ?? 0) > 0;
}

export function productStockStatus(totalStock: unknown): ProductStockStatus | null {
  const count = normalizeStock(totalStock);
  if (count === null) {
    return null;
  }
  if (count === 0) {
    return { level: "sold_out", count, label: "Sold out" };
  }
  if (count <= LOW_PRODUCT_STOCK_THRESHOLD) {
    return { level: "low", count, label: `Low stock · ${count} left` };
  }
  return { level: "available", count, label: `${count} pairs in stock` };
}
