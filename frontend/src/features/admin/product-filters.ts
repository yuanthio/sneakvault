import { unicodeLength } from "@/lib/text-length";

export const ADMIN_PRODUCT_SEARCH_MAX_LENGTH = 100;
export const ADMIN_PRODUCT_PAGE_SIZE = 20;
// Keeps the backend OFFSET far away from integer limits.
const ADMIN_PRODUCT_PAGE_MAX = 100_000;

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export type AdminProductStatus = "all" | "active" | "inactive";

export const ADMIN_PRODUCT_STATUS_OPTIONS: { value: AdminProductStatus; label: string }[] = [
  { value: "all", label: "All statuses" },
  { value: "active", label: "Active" },
  { value: "inactive", label: "Inactive" },
];

export type AdminProductFilters = {
  q: string;
  /** Category ID. IDs are unambiguous, unlike slugs that may look like a UUID. */
  category: string;
  status: AdminProductStatus;
  page: number;
};

export const DEFAULT_ADMIN_PRODUCT_FILTERS: AdminProductFilters = {
  q: "",
  category: "",
  status: "all",
  page: 1,
};

type QueryReader = { get(name: string): string | null };

function cleanSearch(raw: string | null | undefined): string {
  return (raw ?? "").replaceAll("\u0000", "").trim();
}

export function adminProductSearchError(raw: string): string | null {
  return unicodeLength(cleanSearch(raw)) > ADMIN_PRODUCT_SEARCH_MAX_LENGTH
    ? `Search must be at most ${ADMIN_PRODUCT_SEARCH_MAX_LENGTH} characters`
    : null;
}

function normalizeSearch(raw: string | null | undefined): string {
  return Array.from(cleanSearch(raw)).slice(0, ADMIN_PRODUCT_SEARCH_MAX_LENGTH).join("").trim();
}

function normalizeCategory(raw: string | null | undefined): string {
  const value = (raw ?? "").trim();
  return uuidPattern.test(value) ? value.toLowerCase() : "";
}

function normalizePage(page: number): number {
  if (!Number.isFinite(page) || page < 1) {
    return 1;
  }
  return Math.min(Math.floor(page), ADMIN_PRODUCT_PAGE_MAX);
}

export function parseAdminProductStatus(value: unknown): AdminProductStatus {
  return value === "active" || value === "inactive" ? value : "all";
}

function statusFromQuery(raw: string | null): AdminProductStatus {
  const value = (raw ?? "").trim().toLowerCase();
  if (value === "true") return "active";
  if (value === "false") return "inactive";
  return "all";
}

export function parseAdminProductFilters(params: QueryReader): AdminProductFilters {
  const rawPage = (params.get("page") ?? "").trim();
  return {
    q: normalizeSearch(params.get("q")),
    category: normalizeCategory(params.get("category")),
    status: statusFromQuery(params.get("is_active")),
    page: /^\d+$/.test(rawPage) ? normalizePage(Number(rawPage)) : 1,
  };
}

function filterParams(filters: AdminProductFilters, params = new URLSearchParams()): URLSearchParams {
  const search = normalizeSearch(filters.q);
  const category = normalizeCategory(filters.category);
  if (search) params.set("q", search);
  if (category) params.set("category", category);
  if (filters.status === "active") params.set("is_active", "true");
  if (filters.status === "inactive") params.set("is_active", "false");
  return params;
}

export function buildAdminProductsApiPath(filters: AdminProductFilters): string {
  const params = new URLSearchParams({
    page: String(normalizePage(filters.page)),
    page_size: String(ADMIN_PRODUCT_PAGE_SIZE),
  });
  return `/admin/products?${filterParams(filters, params).toString()}`;
}

export function adminProductsPagePath(filters: AdminProductFilters): string {
  const params = filterParams(filters);
  const page = normalizePage(filters.page);
  if (page > 1) params.set("page", String(page));
  const query = params.toString();
  return query ? `/admin/products?${query}` : "/admin/products";
}

/** Any filter change starts again from the first page. */
export function changeAdminProductFilters(
  current: AdminProductFilters,
  patch: Partial<Omit<AdminProductFilters, "page">>,
): AdminProductFilters {
  const next = { ...current, ...patch };
  return {
    q: normalizeSearch(next.q),
    category: normalizeCategory(next.category),
    status: parseAdminProductStatus(next.status),
    page: 1,
  };
}

export function hasAdminProductFilters(filters: AdminProductFilters): boolean {
  return filters.q !== "" || filters.category !== "" || filters.status !== "all";
}

/** Last valid page when the current one emptied out, e.g. after deactivating its only row. */
export function adminProductPageFallback(page: number, totalPages: number | undefined): number | null {
  if (totalPages === undefined || !Number.isFinite(totalPages)) {
    return null;
  }
  const lastPage = Math.max(1, Math.floor(totalPages));
  return page > lastPage ? lastPage : null;
}

export function adminProductCountLabel(total: number): string {
  return `${total} ${total === 1 ? "product" : "products"}`;
}
