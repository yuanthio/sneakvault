import { describe, expect, it } from "vitest";

import { CATALOG_PAGE_SIZE_MAX, SHOE_SIZES, parseCatalogFilters } from "./filters";
import {
  IN_STOCK_CATALOG_PATH,
  LANDING_FETCH_SIZE,
  LANDING_RAIL_SIZE,
  buildLandingContent,
  landingImageSrc,
  pickLandingHero,
  productPath,
  sizeShortcuts,
  splitLandingProducts,
} from "./landing";
import type { ProductListItem } from "./types";

function product(id: string, overrides: Partial<ProductListItem> = {}): ProductListItem {
  return {
    id,
    category_id: "cat-1",
    category_slug: "running",
    category_name: "Running",
    name: `Pair ${id}`,
    slug: `pair-${id}`,
    brand: "SneakVault",
    description: "A lightweight daily trainer for easy miles.",
    base_price: 1000000,
    min_price: 1000000,
    max_price: 1000000,
    total_stock: 20,
    available_size_count: 4,
    low_stock_size_count: 0,
    primary_image: `https://images.unsplash.com/photo-${id}`,
    created_at: "2026-12-23T00:00:00Z",
    ...overrides,
  };
}

function products(count: number, overrides: Partial<ProductListItem> = {}): ProductListItem[] {
  return Array.from({ length: count }, (_, index) => product(String(index + 1), overrides));
}

const ids = (items: ProductListItem[]) => items.map((item) => item.id);

describe("size shortcuts", () => {
  it("links every catalog size to /catalog?size=", () => {
    const shortcuts = sizeShortcuts();
    expect(shortcuts.map((shortcut) => shortcut.size)).toEqual([...SHOE_SIZES]);
    for (const shortcut of shortcuts) {
      expect(shortcut.href).toBe(`/catalog?size=${shortcut.size}`);
      expect(shortcut.label).toBe(`EU ${shortcut.size}`);
      const query = Object.fromEntries(new URL(shortcut.href, "http://localhost").searchParams);
      expect(parseCatalogFilters(query).size).toBe(shortcut.size);
    }
  });

  it("keeps the in-stock link and encodes product slugs", () => {
    expect(IN_STOCK_CATALOG_PATH).toBe("/catalog?in_stock=true");
    expect(productPath("a/b?c")).toBe("/products/a%2Fb%3Fc");
  });
});

describe("splitLandingProducts", () => {
  it("fetches enough products for two full rails within the API limit", () => {
    expect(LANDING_FETCH_SIZE).toBeGreaterThanOrEqual(LANDING_RAIL_SIZE * 2);
    expect(LANDING_FETCH_SIZE).toBeLessThanOrEqual(CATALOG_PAGE_SIZE_MAX);
  });

  it("fills both rails without overlap", () => {
    const pool = products(20);
    const { newest, inStock } = splitLandingProducts(pool, pool);
    expect(ids(newest)).toEqual(ids(pool.slice(0, 8)));
    expect(ids(inStock)).toEqual(ids(pool.slice(8, 16)));
  });

  it("never overlaps at any catalog size", () => {
    for (let count = 0; count <= 24; count += 1) {
      const pool = products(count);
      const { newest, inStock } = splitLandingProducts(pool, [...pool].reverse());
      const shown = [...ids(newest), ...ids(inStock)];
      expect(new Set(shown).size).toBe(shown.length);
      if (count >= 2) {
        expect(newest.length).toBeGreaterThan(0);
        expect(inStock.length).toBeGreaterThan(0);
      }
    }
  });

  it("shares a small catalog between both rails", () => {
    const pool = products(6);
    const { newest, inStock } = splitLandingProducts(pool, pool);
    expect(ids(newest)).toEqual(["1", "2", "3"]);
    expect(ids(inStock)).toEqual(["4", "5", "6"]);
  });

  it("keeps sold-out products out of the in-stock rail", () => {
    const soldOut = products(8, { total_stock: 0, available_size_count: 0 });
    const available = product("9");
    const { newest, inStock } = splitLandingProducts(soldOut, [product("x", { total_stock: 0, available_size_count: 0 }), available]);
    expect(newest).toHaveLength(8);
    expect(ids(inStock)).toEqual(["9"]);
  });

  it("drops duplicates and keeps products from any category the backend returns", () => {
    const shown = product("t", { category_slug: "test", category_name: "test" });
    const pool = [shown, product("1"), product("1"), product("2")];
    const { newest, inStock } = splitLandingProducts(pool, pool);
    expect(ids(newest)).toEqual(["t", "1"]);
    expect(ids(inStock)).toEqual(["2"]);
  });

  it("trusts the newest copy when stock disagrees", () => {
    const newestPool = [product("1"), product("2", { total_stock: 0, available_size_count: 0 })];
    const { inStock } = splitLandingProducts(newestPool, [product("2", { total_stock: 5 })]);
    expect(inStock).toEqual([]);
  });

  it("handles missing payloads and invalid limits", () => {
    const missing = null as unknown as ProductListItem[];
    expect(splitLandingProducts(missing, missing)).toEqual({ newest: [], inStock: [], hasAvailable: false });
    expect(splitLandingProducts(products(4), products(4), Number.NaN).newest).toEqual([]);
  });
});

describe("landing hero", () => {
  it("accepts http(s) images and rewrites local object storage", () => {
    expect(landingImageSrc("https://images.unsplash.com/a")).toBe("https://images.unsplash.com/a");
    expect(landingImageSrc("http://localhost:9000/bucket/a.jpg")).toBe("/silo-assets/bucket/a.jpg");
  });

  it.each(["", "   ", "javascript:alert(1)", "data:image/png;base64,AAAA", "//evil.test/a.png", "/a.png", "https://user:pass@example.com/a.png", null])(
    "rejects image value %s",
    (value) => {
      expect(landingImageSrc(value)).toBeNull();
    },
  );

  it("prefers an in-stock product with a photo", () => {
    const hero = pickLandingHero([
      product("1", { primary_image: "" }),
      product("2", { total_stock: 0, available_size_count: 0 }),
      product("3"),
    ]);
    expect(hero?.product.id).toBe("3");
  });

  it("falls back to a sold-out photo, then to no hero", () => {
    expect(pickLandingHero([product("1", { total_stock: 0, available_size_count: 0 })])?.product.id).toBe("1");
    expect(pickLandingHero([product("1", { primary_image: "" })])).toBeNull();
  });
});

describe("buildLandingContent", () => {
  it("keeps every returned category and keeps the hero out of the carousel", () => {
    const pool = products(20);
    const content = buildLandingContent({
      categories: [
        { id: "1", name: "Running", slug: "running", description: "" },
        { id: "2", name: "test", slug: "test", description: "" },
      ],
      newest: pool,
      inStock: pool,
    });
    expect(content.categories.map((category) => category.slug)).toEqual(["running", "test"]);
    expect(content.hero?.product.id).toBe("1");
    expect(content.carousel).toHaveLength(LANDING_RAIL_SIZE);
    expect(ids(content.carousel)).not.toContain("1");
  });

  it("explains why the in-stock rail is empty", () => {
    const single = buildLandingContent({ categories: [], newest: products(1), inStock: products(1) });
    expect(single.inStock).toEqual([]);
    expect(single.inStockEmptyLabel).toContain("Newest products");
    expect(ids(single.carousel)).toEqual(["1"]);

    const empty = buildLandingContent({ categories: [], newest: [], inStock: [] });
    expect(empty.hero).toBeNull();
    expect(empty.inStockEmptyLabel).toBe("No pairs currently have size stock.");
  });
});
