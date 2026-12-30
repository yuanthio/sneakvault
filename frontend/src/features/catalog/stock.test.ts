import { describe, expect, it } from "vitest";

import { LOW_PRODUCT_STOCK_THRESHOLD, hasStock, normalizeStock, productStockStatus } from "./stock";

describe("product stock status", () => {
  it("marks zero and negative stock as sold out", () => {
    expect(productStockStatus(0)).toEqual({ level: "sold_out", count: 0, label: "Sold out" });
    expect(productStockStatus(-4)?.level).toBe("sold_out");
  });

  it("flags low stock up to the threshold", () => {
    expect(productStockStatus(1)).toEqual({ level: "low", count: 1, label: "Low stock · 1 left" });
    expect(productStockStatus(LOW_PRODUCT_STOCK_THRESHOLD)?.level).toBe("low");
  });

  it("shows remaining pairs above the threshold", () => {
    expect(productStockStatus(LOW_PRODUCT_STOCK_THRESHOLD + 1)?.level).toBe("available");
    expect(productStockStatus(42)?.label).toBe("42 pairs in stock");
  });

  it("rounds fractional stock down", () => {
    expect(normalizeStock(7.9)).toBe(7);
    expect(hasStock(0.5)).toBe(false);
  });

  it("makes no stock claim for unusable values", () => {
    for (const value of [Number.NaN, Number.POSITIVE_INFINITY, null, undefined, "12"]) {
      expect(productStockStatus(value)).toBeNull();
      expect(hasStock(value)).toBe(false);
    }
  });
});
