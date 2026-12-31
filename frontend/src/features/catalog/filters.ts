import { unicodeLength } from "@/lib/text-length";

import type { CatalogFilters, CatalogMeta, ProductPage, ProductSort } from "./types";

export const CATALOG_SEARCH_MAX_LENGTH = 100;
export const CATALOG_BRAND_MAX_LENGTH = 100;
export const CATALOG_PAGE_SIZE_MAX = 100;
export const CATALOG_BRAND_LIST_MAX = 200;

export const DEFAULT_CATALOG_FILTERS: CatalogFilters = {
  page: 1,
  pageSize: 20,
  q: "",
  category: "",
  brand: "",
  size: "",
  minPrice: "",
  maxPrice: "",
  inStock: false,
  sort: "newest",
};

export const SHOE_SIZES = ["38", "39", "40", "41", "42", "43", "44", "45"] as const;

export const SORT_OPTIONS: { value: ProductSort; label: string }[] = [
  { value: "newest", label: "Newest" },
  { value: "price_asc", label: "Price: low to high" },
  { value: "price_desc", label: "Price: high to low" },
];

type SearchParamsLike = Record<string, string | string[] | undefined>;

function firstValue(value: string | string[] | undefined): string {
  if (Array.isArray(value)) {
    return value[0] ?? "";
  }
  return value ?? "";
}

// The backend rejects NUL characters, which would turn a crafted URL into an error page.
function stripNul(raw: string): string {
  return raw.replaceAll("\u0000", "");
}

function isWellFormedText(raw: string): boolean {
  return raw.isWellFormed();
}

export function sanitizeCatalogSearch(raw: string): string {
  if (!isWellFormedText(raw)) {
    return "";
  }
  const trimmed = stripNul(raw).trim();
  if (unicodeLength(trimmed) <= CATALOG_SEARCH_MAX_LENGTH) {
    return trimmed;
  }
  return Array.from(trimmed).slice(0, CATALOG_SEARCH_MAX_LENGTH).join("");
}

// Brand matching is exact, so a value the API would reject is dropped instead of
// rewritten into a different brand. That includes NUL, malformed Unicode, and length.
export function sanitizeCatalogBrand(raw: string): string {
  if (!isWellFormedText(raw) || raw.includes("\u0000")) {
    return "";
  }
  const trimmed = raw.trim();
  if (!trimmed || unicodeLength(trimmed) > CATALOG_BRAND_MAX_LENGTH) {
    return "";
  }
  return trimmed;
}

function parseSort(raw: string): ProductSort {
  if (raw === "price_asc" || raw === "price_desc" || raw === "newest") {
    return raw;
  }
  return "newest";
}

function normalizePageSize(pageSize: number): number {
  if (!Number.isFinite(pageSize) || pageSize <= 0) {
    return DEFAULT_CATALOG_FILTERS.pageSize;
  }
  return Math.min(Math.floor(pageSize), CATALOG_PAGE_SIZE_MAX);
}

export function parseCatalogFilters(params: SearchParamsLike): CatalogFilters {
  const page = Number.parseInt(firstValue(params.page), 10);
  const pageSize = Number.parseInt(firstValue(params.page_size), 10);
  const inStockRaw = firstValue(params.in_stock).toLowerCase();

  return {
    page: Number.isFinite(page) && page > 0 ? page : 1,
    pageSize: normalizePageSize(pageSize),
    q: sanitizeCatalogSearch(firstValue(params.q)),
    category: stripNul(firstValue(params.category)).trim(),
    brand: sanitizeCatalogBrand(firstValue(params.brand)),
    size: stripNul(firstValue(params.size)).trim(),
    minPrice: firstValue(params.min_price).trim(),
    maxPrice: firstValue(params.max_price).trim(),
    inStock: inStockRaw === "1" || inStockRaw === "true" || inStockRaw === "yes",
    sort: parseSort(firstValue(params.sort)),
  };
}

export function catalogFiltersToSearchParams(filters: CatalogFilters): URLSearchParams {
  const params = new URLSearchParams();
  const search = sanitizeCatalogSearch(filters.q);
  if (search) params.set("q", search);
  if (filters.category) params.set("category", filters.category);
  const brand = sanitizeCatalogBrand(filters.brand);
  if (brand) params.set("brand", brand);
  if (filters.size) params.set("size", filters.size);
  if (filters.minPrice) params.set("min_price", filters.minPrice);
  if (filters.maxPrice) params.set("max_price", filters.maxPrice);
  if (filters.inStock) params.set("in_stock", "true");
  if (filters.sort !== "newest") params.set("sort", filters.sort);
  if (filters.page > 1) params.set("page", String(filters.page));
  const pageSize = normalizePageSize(filters.pageSize);
  if (pageSize !== 20) params.set("page_size", String(pageSize));
  return params;
}

export function catalogFiltersToQuery(filters: CatalogFilters): Record<string, string | number | boolean> {
  const query: Record<string, string | number | boolean> = {
    page: filters.page,
    page_size: normalizePageSize(filters.pageSize),
    sort: filters.sort,
  };
  const search = sanitizeCatalogSearch(filters.q);
  if (search) query.q = search;
  if (filters.category) query.category = filters.category;
  const brand = sanitizeCatalogBrand(filters.brand);
  if (brand) query.brand = brand;
  if (filters.size) query.size = filters.size;
  if (filters.minPrice) query.min_price = filters.minPrice;
  if (filters.maxPrice) query.max_price = filters.maxPrice;
  if (filters.inStock) query.in_stock = true;
  return query;
}

/**
 * Returns the last valid page when the requested one is past the end, for example
 * after an admin hides a category. Returns null when the page is in range.
 */
export function outOfRangePageTarget(page: number, meta: CatalogMeta | undefined): number | null {
  if (!meta || !Number.isFinite(meta.total_pages)) {
    return null;
  }
  const lastPage = Math.max(1, Math.floor(meta.total_pages));
  return page > lastPage ? lastPage : null;
}

// Server-rendered products belong only to the filters that produced them.
// Reusing that payload for another page would cache the previous page under the new key.
export function catalogInitialData(
  filters: CatalogFilters,
  initialFilters: CatalogFilters,
  initialData: ProductPage | undefined,
): ProductPage | undefined {
  if (!initialData || !filtersEqual(filters, initialFilters)) {
    return undefined;
  }
  return initialData;
}

export function filtersEqual(a: CatalogFilters, b: CatalogFilters): boolean {
  return (
    a.page === b.page &&
    a.pageSize === b.pageSize &&
    a.q === b.q &&
    a.category === b.category &&
    a.brand === b.brand &&
    a.size === b.size &&
    a.minPrice === b.minPrice &&
    a.maxPrice === b.maxPrice &&
    a.inStock === b.inStock &&
    a.sort === b.sort
  );
}
