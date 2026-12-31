import {
  DEFAULT_CATALOG_FILTERS,
  catalogFiltersToSearchParams,
  parseCatalogFilters,
  sanitizeCatalogSearch,
} from "./filters";
import type { CatalogFilters } from "./types";
import { unicodeLength } from "@/lib/text-length";

export const STORE_HOME_PATH = "/";
export const CATALOG_PAGE_PATH = "/catalog";
export { CATALOG_SEARCH_MAX_LENGTH, sanitizeCatalogSearch } from "./filters";

const CATALOG_QUERY_KEYS = [
  "q",
  "category",
  "brand",
  "size",
  "min_price",
  "max_price",
  "in_stock",
  "sort",
  "page",
  "page_size",
] as const;

type SearchParamsLike = Record<string, string | string[] | undefined>;

function firstValue(value: string | string[] | undefined): string {
  if (Array.isArray(value)) {
    return value[0] ?? "";
  }
  return value ?? "";
}

export function catalogPagePath(filters: CatalogFilters = DEFAULT_CATALOG_FILTERS): string {
  const params = catalogFiltersToSearchParams(filters);
  const query = params.toString();
  return query ? `${CATALOG_PAGE_PATH}?${query}` : CATALOG_PAGE_PATH;
}

export function catalogSearchPath(rawQuery: string): string {
  return catalogPagePath({
    ...DEFAULT_CATALOG_FILTERS,
    q: sanitizeCatalogSearch(rawQuery),
  });
}

export function landingCatalogRedirectPath(params: SearchParamsLike): string | null {
  const hasCatalogQuery = CATALOG_QUERY_KEYS.some((key) => firstValue(params[key]).trim() !== "");
  if (!hasCatalogQuery) {
    return null;
  }
  return catalogPagePath(parseCatalogFilters(params));
}

export function descriptionSnippet(description: string, maxChars = 110): string {
  const normalized = description.replace(/\s+/g, " ").trim();
  if (!normalized) {
    return "";
  }
  if (unicodeLength(normalized) <= maxChars) {
    return normalized;
  }
  return `${Array.from(normalized).slice(0, maxChars).join("").trimEnd()}…`;
}
