import { describe, expect, it } from "vitest";

import { categorySchema, productSchema, shippingRateSchema, variantSchema } from "./schemas";

describe("admin schemas", () => {
  it("accepts a valid category", () => {
    expect(categorySchema.parse({ name: "Trail", slug: "", description: "", is_storefront: true }).name).toBe("Trail");
  });

  it("accepts seeded catalog UUIDs", () => {
    const result = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "Vault Runner Pro",
      brand: "SneakVault",
      description: "A durable daily trainer with a stable heel.",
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
      description: "A durable daily trainer with a stable heel.",
      base_price: 1000,
      is_active: true,
    });
    expect(result.success).toBe(false);
  });

  it("rejects a product description outside 20 to 2000 characters", () => {
    const short = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "Vault Runner Pro",
      brand: "SneakVault",
      description: "too short",
      base_price: 1499000,
      is_active: true,
    });
    const long = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "Vault Runner Pro",
      brand: "SneakVault",
      description: "a".repeat(2001),
      base_price: 1499000,
      is_active: true,
    });
    expect(short.success).toBe(false);
    expect(long.success).toBe(false);
  });

  it("counts description length in Unicode characters", () => {
    const tooFewEmoji = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "Vault Runner Pro",
      brand: "SneakVault",
      description: "😀".repeat(10),
      base_price: 1499000,
      is_active: true,
    });
    const enoughEmoji = productSchema.safeParse({
      category_id: "11111111-1111-1111-1111-111111111101",
      name: "Vault Runner Pro",
      brand: "SneakVault",
      description: "😀".repeat(20),
      base_price: 1499000,
      is_active: true,
    });
    expect(tooFewEmoji.success).toBe(false);
    expect(enoughEmoji.success).toBe(true);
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
