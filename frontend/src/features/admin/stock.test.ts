import { describe, expect, it } from "vitest";

import { isLowStock, lowStockLabel } from "./stock";

describe("lowStockLabel", () => {
  it("labels stock at or below the default threshold as low", () => {
    expect(isLowStock(3)).toBe(true);
    expect(lowStockLabel(3)).toBe("Low stock");
    expect(lowStockLabel(1)).toBe("Low stock");
  });

  it("labels zero or negative stock as out of stock", () => {
    expect(lowStockLabel(0)).toBe("Out of stock");
    expect(lowStockLabel(-1)).toBe("Out of stock");
  });

  it("labels healthy stock as in stock", () => {
    expect(isLowStock(4)).toBe(false);
    expect(lowStockLabel(8)).toBe("In stock");
  });
});
