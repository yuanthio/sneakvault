import { describe, expect, it } from "vitest";

import { hasAvailableSizes, normalizeSizeCount, productStockStatus } from "./stock";

const counts = (available: unknown, low: unknown) => ({
  available_size_count: available,
  low_stock_size_count: low,
});

describe("product stock status", () => {
  it("marks a product without available sizes as sold out", () => {
    expect(productStockStatus(counts(0, 0))).toEqual({
      level: "sold_out",
      count: 0,
      label: "Sold out",
      summary: "Sold out",
    });
    expect(hasAvailableSizes(counts(0, 0))).toBe(false);
  });

  it("flags low stock only when every available size is low", () => {
    expect(productStockStatus(counts(3, 3))).toEqual({
      level: "low",
      count: 3,
      label: "3 sizes available",
      summary: "Low stock · 3 sizes available",
    });
    expect(productStockStatus(counts(1, 1))?.summary).toBe("Low stock · 1 size available");
    expect(productStockStatus(counts(3, 2))?.level).toBe("available");
  });

  it("shows the number of available sizes", () => {
    expect(productStockStatus(counts(5, 0))).toEqual({
      level: "available",
      count: 5,
      label: "5 sizes available",
      summary: "5 sizes available",
    });
    expect(productStockStatus(counts(1, 0))?.label).toBe("1 size available");
    expect(hasAvailableSizes(counts(1, 0))).toBe(true);
  });

  it("ignores the summed pair count", () => {
    const product = { total_stock: 4, ...counts(4, 0) };
    expect(productStockStatus(product)?.label).toBe("4 sizes available");
    const legacy = { total_stock: 20 } as { available_size_count?: unknown };
    expect(productStockStatus(legacy)).toBeNull();
  });

  it("makes no stock claim for unusable counts", () => {
    for (const value of [-1, 1.5, Number.NaN, Number.POSITIVE_INFINITY, null, undefined, "3"]) {
      expect(normalizeSizeCount(value)).toBeNull();
      expect(productStockStatus(counts(value, 0))).toBeNull();
      expect(hasAvailableSizes(counts(value, 0))).toBe(false);
    }
    expect(productStockStatus(null)).toBeNull();
    expect(hasAvailableSizes(undefined)).toBe(false);
  });

  it("does not warn about low stock from an inconsistent count", () => {
    for (const low of [4, -1, "3", undefined]) {
      expect(productStockStatus(counts(3, low))?.level).toBe("available");
    }
  });
});
