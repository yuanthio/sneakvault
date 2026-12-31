import { describe, expect, it } from "vitest";
import {
  CATALOG_SEARCH_MAX_LENGTH,
  DEFAULT_CATALOG_FILTERS,
  catalogFiltersToQuery,
  catalogFiltersToSearchParams,
  catalogInitialData,
  filtersEqual,
  outOfRangePageTarget,
  parseCatalogFilters,
  sanitizeCatalogSearch,
} from "./filters";
import type { ProductPage } from "./types";

describe("outOfRangePageTarget", () => {
  const meta = (totalPages: number) => ({ page: 1, page_size: 20, total_items: 0, total_pages: totalPages });

  it("returns the last page when the requested page no longer exists", () => {
    expect(outOfRangePageTarget(5, meta(3))).toBe(3);
    expect(outOfRangePageTarget(2, meta(0))).toBe(1);
  });

  it("leaves valid pages and missing metadata alone", () => {
    expect(outOfRangePageTarget(3, meta(3))).toBeNull();
    expect(outOfRangePageTarget(1, meta(0))).toBeNull();
    expect(outOfRangePageTarget(4, undefined)).toBeNull();
    expect(outOfRangePageTarget(4, meta(Number.NaN))).toBeNull();
  });
});

describe("parseCatalogFilters", () => {
  it("strips NUL characters the backend rejects", () => {
    const filters = parseCatalogFilters({ q: "run\u0000ner", category: "\u0000trail", size: "4\u00002" });
    expect([filters.q, filters.category, filters.size]).toEqual(["runner", "trail", "42"]);
  });

  it("applies defaults for empty params", () => {
    expect(parseCatalogFilters({})).toEqual(DEFAULT_CATALOG_FILTERS);
  });

  it("parses filters and normalizes invalid page values", () => {
    const parsed = parseCatalogFilters({
      page: "0",
      page_size: ["12"],
      q: "  Vault ",
      category: "running",
      brand: "  Apex Lab  ",
      size: "42",
      min_price: "1000000",
      max_price: "2000000",
      in_stock: "true",
      sort: "price_asc",
    });

    expect(parsed).toEqual({
      page: 1,
      pageSize: 12,
      q: "Vault",
      category: "running",
      brand: "Apex Lab",
      size: "42",
      minPrice: "1000000",
      maxPrice: "2000000",
      inStock: true,
      sort: "price_asc",
    });
  });

  it("falls back to newest for unknown sort", () => {
    expect(parseCatalogFilters({ sort: "popular" }).sort).toBe("newest");
  });

  it("drops brand values the API would reject", () => {
    expect(parseCatalogFilters({ brand: "a".repeat(101) }).brand).toBe("");
    expect(parseCatalogFilters({ brand: "Nike\u0000" }).brand).toBe("");
    expect(parseCatalogFilters({ brand: "Apex\u0000Lab" }).brand).toBe("");
    expect(parseCatalogFilters({ brand: "\uD800" }).brand).toBe("");
    expect(parseCatalogFilters({ q: "\uD800" }).q).toBe("");
    expect(parseCatalogFilters({ brand: ["Apex Lab", "Forge"] }).brand).toBe("Apex Lab");
  });

  it("caps oversized search text", () => {
    const oversized = ` ${"a".repeat(CATALOG_SEARCH_MAX_LENGTH + 20)} `;
    expect(sanitizeCatalogSearch(oversized)).toHaveLength(CATALOG_SEARCH_MAX_LENGTH);
    expect(parseCatalogFilters({ q: oversized }).q).toHaveLength(CATALOG_SEARCH_MAX_LENGTH);
  });

  it("caps oversized page size to the catalog maximum", () => {
    expect(parseCatalogFilters({ page_size: "1000" }).pageSize).toBe(100);
  });
});

describe("catalogFiltersToSearchParams", () => {
  it("omits default values from the query string", () => {
    const params = catalogFiltersToSearchParams(DEFAULT_CATALOG_FILTERS);
    expect(params.toString()).toBe("");
  });

  it("serializes only active filters", () => {
    const params = catalogFiltersToSearchParams({
      ...DEFAULT_CATALOG_FILTERS,
      q: "Apex",
      category: "basketball",
      brand: "Apex Lab",
      inStock: true,
      sort: "price_desc",
      page: 2,
    });
    expect(params.get("q")).toBe("Apex");
    expect(params.get("category")).toBe("basketball");
    expect(params.get("brand")).toBe("Apex Lab");
    expect(params.get("in_stock")).toBe("true");
    expect(params.get("sort")).toBe("price_desc");
    expect(params.get("page")).toBe("2");
  });
});

describe("catalogFiltersToQuery", () => {
  it("always includes pagination and sort", () => {
    expect(catalogFiltersToQuery(DEFAULT_CATALOG_FILTERS)).toEqual({
      page: 1,
      page_size: 20,
      sort: "newest",
    });
  });
});

describe("catalogInitialData", () => {
  const initialData: ProductPage = {
    items: [],
    meta: { page: 1, page_size: 20, total_items: 25, total_pages: 2 },
  };

  it("reuses server data for the filters that produced it", () => {
    expect(catalogInitialData(DEFAULT_CATALOG_FILTERS, { ...DEFAULT_CATALOG_FILTERS }, initialData)).toBe(
      initialData,
    );
  });

  it("does not reuse server data for another page or filter set", () => {
    expect(
      catalogInitialData({ ...DEFAULT_CATALOG_FILTERS, page: 2 }, DEFAULT_CATALOG_FILTERS, initialData),
    ).toBeUndefined();
    expect(
      catalogInitialData(
        { ...DEFAULT_CATALOG_FILTERS, category: "running" },
        DEFAULT_CATALOG_FILTERS,
        initialData,
      ),
    ).toBeUndefined();
    expect(
      catalogInitialData(
        { ...DEFAULT_CATALOG_FILTERS, brand: "Apex Lab" },
        DEFAULT_CATALOG_FILTERS,
        initialData,
      ),
    ).toBeUndefined();
    expect(catalogInitialData(DEFAULT_CATALOG_FILTERS, DEFAULT_CATALOG_FILTERS, undefined)).toBeUndefined();
  });
});

describe("filtersEqual", () => {
  it("compares filter objects by value", () => {
    expect(filtersEqual(DEFAULT_CATALOG_FILTERS, { ...DEFAULT_CATALOG_FILTERS })).toBe(true);
    expect(
      filtersEqual(DEFAULT_CATALOG_FILTERS, {
        ...DEFAULT_CATALOG_FILTERS,
        q: "runner",
      }),
    ).toBe(false);
  });
});
