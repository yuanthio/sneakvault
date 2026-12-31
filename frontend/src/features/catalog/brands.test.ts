import { describe, expect, it } from "vitest";

import { resolveBrandFilter, storeBrands } from "./brands";
import { sizeGuideRows } from "./size-guide";
import { SHOE_SIZES } from "./filters";

describe("storeBrands", () => {
  it("keeps usable brand options and drops unsafe rows", () => {
    expect(
      storeBrands([
        { name: " Apex Lab ", product_count: 4 },
        { name: "apex lab", product_count: 2 },
        { name: "", product_count: 1 },
        { name: "Forge", product_count: 0 },
        { name: "a".repeat(101), product_count: 1 },
        null,
      ]),
    ).toEqual([{ name: "Apex Lab", product_count: 4 }]);
  });

  it("returns an empty list for a malformed payload", () => {
    expect(storeBrands({ name: "Apex Lab" })).toEqual([]);
  });
});

describe("resolveBrandFilter", () => {
  const brands = [{ name: "Apex Lab", product_count: 4 }];

  it("maps a differently cased brand onto the stored name", () => {
    expect(resolveBrandFilter(" apex lab ", brands)).toBe("Apex Lab");
  });

  it("keeps an unknown brand and drops an empty value", () => {
    expect(resolveBrandFilter("Unknown Co", brands)).toBe("Unknown Co");
    expect(resolveBrandFilter("   ", brands)).toBe("");
  });
});

describe("sizeGuideRows", () => {
  it("covers every catalog EU size", () => {
    expect(sizeGuideRows().map((row) => row.eu)).toEqual([...SHOE_SIZES]);
  });
});
