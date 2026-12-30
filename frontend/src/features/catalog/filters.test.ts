import { describe, expect, it } from "vitest";
import {
  CATALOG_SEARCH_MAX_LENGTH,
  DEFAULT_CATALOG_FILTERS,
  catalogFiltersToQuery,
  catalogFiltersToSearchParams,
  catalogInitialData,
  filtersEqual,
  parseCatalogFilters,
  sanitizeCatalogSearch,
} from "./filters";
import type { ProductPage } from "./types";

describe("parseCatalogFilters", () => {
  it("applies defaults for empty params", () => {
    expect(parseCatalogFilters({})).toEqual(DEFAULT_CATALOG_FILTERS);
  });

  it("parses filters and normalizes invalid page values", () => {
    const parsed = parseCatalogFilters({
      page: "0",
      page_size: ["12"],
      q: "  Vault ",
      category: "running",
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
      inStock: true,
      sort: "price_desc",
      page: 2,
    });
    expect(params.get("q")).toBe("Apex");
    expect(params.get("category")).toBe("basketball");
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
