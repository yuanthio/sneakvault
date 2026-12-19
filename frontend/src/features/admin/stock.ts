export const LOW_STOCK_THRESHOLD = 3;

export function isLowStock(stock: number): boolean {
  return Number.isFinite(stock) && stock <= LOW_STOCK_THRESHOLD;
}

export function lowStockLabel(stock: number): string {
  if (!Number.isFinite(stock) || stock <= 0) {
    return "Out of stock";
  }
  if (stock <= LOW_STOCK_THRESHOLD) {
    return "Low stock";
  }
  return "In stock";
}
