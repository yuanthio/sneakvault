export type ProductStockStatus = {
  level: "sold_out" | "low" | "available";
  count: number;
  /** Available size count, or "Sold out" when no size is left. */
  label: string;
  /** Full status text for surfaces that show a single line. */
  summary: string;
};

export type SizeStockCounts = {
  available_size_count?: unknown;
  low_stock_size_count?: unknown;
};

export const LOW_STOCK_LABEL = "Low stock";

/** Returns a whole size count, or null when the value cannot be a count. */
export function normalizeSizeCount(value: unknown): number | null {
  if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 0) {
    return null;
  }
  return value;
}

export function hasAvailableSizes(counts: SizeStockCounts | null | undefined): boolean {
  return (normalizeSizeCount(counts?.available_size_count) ?? 0) > 0;
}

export function availableSizesLabel(count: number): string {
  return `${count} ${count === 1 ? "size" : "sizes"} available`;
}

export function productStockStatus(counts: SizeStockCounts | null | undefined): ProductStockStatus | null {
  const count = normalizeSizeCount(counts?.available_size_count);
  if (count === null) {
    return null;
  }
  if (count === 0) {
    return { level: "sold_out", count, label: "Sold out", summary: "Sold out" };
  }

  const label = availableSizesLabel(count);
  // The backend counts sizes with 1–3 pairs left. An unusable or inconsistent
  // low-stock count never matches, so it cannot raise a false warning.
  if (normalizeSizeCount(counts?.low_stock_size_count) === count) {
    return { level: "low", count, label, summary: `${LOW_STOCK_LABEL} · ${label}` };
  }
  return { level: "available", count, label, summary: label };
}
