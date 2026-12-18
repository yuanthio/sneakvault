import { beforeEach, describe, expect, it, vi } from "vitest";

import type { ProductDetail } from "@/features/catalog/types";

import type { CartItem } from "./types";
import { validateCartAgainstCatalog } from "./validate-stock";

vi.mock("@/features/catalog/api", () => ({
  getProductBySlug: vi.fn(),
}));

import { getProductBySlug } from "@/features/catalog/api";

const getProductBySlugMock = vi.mocked(getProductBySlug);

const baseItem = (overrides: Partial<CartItem> = {}): CartItem => ({
  product_id: "p1",
  product_variant_id: "v1",
  product_name: "Vault Runner",
  product_slug: "vault-runner",
  size: "42",
  sku: "VR-42",
  unit_price: 1_000_000,
  quantity: 2,
  stock: 5,
  image_url: "/img.jpg",
  ...overrides,
});

const detail = (overrides: Partial<ProductDetail> = {}): ProductDetail => ({
  id: "p1",
  category_id: "c1",
  category_slug: "running",
  category_name: "Running",
  name: "Vault Runner",
  slug: "vault-runner",
  brand: "SneakVault",
  description: "desc",
  base_price: 1_000_000,
  min_price: 999_000,
  max_price: 999_000,
  total_stock: 3,
  images: [{ id: "i1", image_url: "/fresh.jpg", is_primary: true, sort_order: 0 }],
  variants: [
    {
      id: "v1",
      size: "42",
      sku: "VR-42",
      price: 999_000,
      stock: 3,
      available: true,
    },
  ],
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
  ...overrides,
});

describe("validateCartAgainstCatalog", () => {
  beforeEach(() => {
    getProductBySlugMock.mockReset();
  });

  it("returns empty result for empty cart", async () => {
    await expect(validateCartAgainstCatalog([])).resolves.toEqual({
      items: [],
      removedCount: 0,
      adjustedCount: 0,
    });
    expect(getProductBySlugMock).not.toHaveBeenCalled();
  });

  it("clamps quantity and refreshes price/stock from catalog", async () => {
    getProductBySlugMock.mockResolvedValueOnce(detail());
    const result = await validateCartAgainstCatalog([baseItem({ quantity: 9, stock: 5 })]);
    expect(result.removedCount).toBe(0);
    expect(result.adjustedCount).toBe(1);
    expect(result.items).toHaveLength(1);
    expect(result.items[0]?.quantity).toBe(3);
    expect(result.items[0]?.unit_price).toBe(999_000);
    expect(result.items[0]?.stock).toBe(3);
    expect(result.items[0]?.image_url).toBe("/fresh.jpg");
  });

  it("removes lines when product fetch fails or variant is unavailable", async () => {
    getProductBySlugMock.mockRejectedValueOnce(new Error("not found"));
    const missingProduct = await validateCartAgainstCatalog([baseItem()]);
    expect(missingProduct.removedCount).toBe(1);
    expect(missingProduct.items).toHaveLength(0);

    getProductBySlugMock.mockResolvedValueOnce(
      detail({
        variants: [
          {
            id: "v1",
            size: "42",
            sku: "VR-42",
            price: 999_000,
            stock: 0,
            available: false,
          },
        ],
      }),
    );
    const soldOut = await validateCartAgainstCatalog([baseItem()]);
    expect(soldOut.removedCount).toBe(1);
    expect(soldOut.items).toHaveLength(0);
  });
});
