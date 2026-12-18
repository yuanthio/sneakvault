import { describe, expect, it } from "vitest";
import {
  DEFAULT_CATALOG_FILTERS,
  catalogFiltersToQuery,
  catalogFiltersToSearchParams,
  filtersEqual,
  parseCatalogFilters,
} from "./filters";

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
