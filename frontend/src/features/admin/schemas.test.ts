import { describe, expect, it } from "vitest";

import { categorySchema, productSchema, shippingRateSchema, variantSchema } from "./schemas";

describe("admin schemas", () => {
  it("accepts a valid category", () => {
    expect(categorySchema.parse({ name: "Trail", slug: "", description: "" }).name).toBe("Trail");
  });

  it("accepts seeded catalog UUIDs", () => {
    const result = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "Vault Runner Pro",
      brand: "SneakVault",
      base_price: 1499000,
      is_active: true,
    });
    expect(result.success).toBe(true);
  });

  it("rejects a short product name", () => {
    const result = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "A",
      brand: "SneakVault",
      base_price: 1000,
      is_active: true,
    });
    expect(result.success).toBe(false);
  });

  it("rejects negative variant stock", () => {
    const result = variantSchema.safeParse({ size: "42", sku: "VR-42", stock: -1 });
    expect(result.success).toBe(false);
  });

  it("accepts numeric variant stock", () => {
    const result = variantSchema.safeParse({ size: "42", sku: "VR-42", stock: 3 });
    expect(result.success).toBe(true);
  });
});

describe("shippingRateSchema", () => {
  it("accepts an explicit zero fee", () => {
    const result = shippingRateSchema.parse({ city: "Medan", fee: "0", is_default: false });
    expect(result.fee).toBe(0);
  });

  it("rejects a missing fee instead of treating it as zero", () => {
    const result = shippingRateSchema.safeParse({ city: "Medan", fee: "", is_default: false });
    expect(result.success).toBe(false);
  });

  it("rejects a short city name", () => {
    const result = shippingRateSchema.safeParse({ city: "J", fee: "15000", is_default: false });
    expect(result.success).toBe(false);
  });
});
