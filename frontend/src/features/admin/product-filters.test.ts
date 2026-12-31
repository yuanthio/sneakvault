import { describe, expect, it } from "vitest";

import {
  ADMIN_PRODUCT_SEARCH_MAX_LENGTH,
  DEFAULT_ADMIN_PRODUCT_FILTERS,
  adminProductCountLabel,
  adminProductPageFallback,
  adminProductSearchError,
  adminProductsPagePath,
  buildAdminProductsApiPath,
  changeAdminProductFilters,
  hasAdminProductFilters,
  parseAdminProductFilters,
  parseAdminProductStatus,
} from "./product-filters";

const categoryID = "11111111-1111-1111-1111-11111111110a";
const parse = (query: string) => parseAdminProductFilters(new URLSearchParams(query));
const apiQuery = (path: string) => new URL(path, "http://localhost").searchParams;

describe("admin product filters", () => {
  it("defaults to every product on the first page", () => {
    expect(parse("")).toEqual(DEFAULT_ADMIN_PRODUCT_FILTERS);
    expect(buildAdminProductsApiPath(DEFAULT_ADMIN_PRODUCT_FILTERS)).toBe("/admin/products?page=1&page_size=20");
    expect(adminProductsPagePath(DEFAULT_ADMIN_PRODUCT_FILTERS)).toBe("/admin/products");
    expect(hasAdminProductFilters(DEFAULT_ADMIN_PRODUCT_FILTERS)).toBe(false);
  });

  it("round-trips filters through the page URL", () => {
    const filters = { q: "air max & co", category: categoryID, status: "inactive" as const, page: 3 };
    const path = adminProductsPagePath(filters);
    expect(parse(path.split("?")[1])).toEqual(filters);
    expect(hasAdminProductFilters(filters)).toBe(true);
  });

  it("maps status to the is_active parameter", () => {
    const active = apiQuery(buildAdminProductsApiPath({ ...DEFAULT_ADMIN_PRODUCT_FILTERS, status: "active" }));
    const inactive = apiQuery(buildAdminProductsApiPath({ ...DEFAULT_ADMIN_PRODUCT_FILTERS, status: "inactive" }));
    expect(active.get("is_active")).toBe("true");
    expect(inactive.get("is_active")).toBe("false");
    expect(parse("is_active=TRUE").status).toBe("active");
    expect(parseAdminProductStatus("deleted")).toBe("all");
  });

  it("drops invalid URL values", () => {
    expect(parse("category=running&is_active=maybe&page=-2")).toEqual(DEFAULT_ADMIN_PRODUCT_FILTERS);
    expect(parse("page=2abc").page).toBe(1);
    expect(parse("page=0").page).toBe(1);
    expect(parse("page=99999999999").page).toBe(100_000);
    expect(parse(`category=${categoryID.toUpperCase()}`).category).toBe(categoryID);
  });

  it("cannot inject extra query parameters through search", () => {
    const query = apiQuery(buildAdminProductsApiPath({ ...DEFAULT_ADMIN_PRODUCT_FILTERS, q: "x&is_active=false" }));
    expect(query.get("q")).toBe("x&is_active=false");
    expect(query.has("is_active")).toBe(false);
  });

  it("enforces the backend search limit in characters", () => {
    const limit = "👟".repeat(ADMIN_PRODUCT_SEARCH_MAX_LENGTH);
    expect(adminProductSearchError(`  ${limit}  `)).toBeNull();
    expect(adminProductSearchError(`${limit}a`)).toContain("100");
    expect(parse(`q=${"a".repeat(150)}`).q).toHaveLength(ADMIN_PRODUCT_SEARCH_MAX_LENGTH);
    expect(parse("q=a%00b").q).toBe("ab");
  });

  it("returns to the first page when a filter changes", () => {
    const current = { ...DEFAULT_ADMIN_PRODUCT_FILTERS, q: "runner", page: 4 };
    expect(changeAdminProductFilters(current, { status: "active" })).toEqual({
      ...current,
      status: "active",
      page: 1,
    });
    expect(changeAdminProductFilters(current, { q: "  trail " }).q).toBe("trail");
  });

  it("falls back to the last page when the current one is empty", () => {
    expect(adminProductPageFallback(3, 2)).toBe(2);
    expect(adminProductPageFallback(2, 0)).toBe(1);
    expect(adminProductPageFallback(1, 0)).toBeNull();
    expect(adminProductPageFallback(2, 2)).toBeNull();
    expect(adminProductPageFallback(2, undefined)).toBeNull();
  });

  it("labels the result count", () => {
    expect(adminProductCountLabel(1)).toBe("1 product");
    expect(adminProductCountLabel(0)).toBe("0 products");
  });
});
