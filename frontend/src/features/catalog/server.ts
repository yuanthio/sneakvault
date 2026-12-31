import { cache } from "react";

import { storeBrands } from "./brands";
import { catalogFiltersToQuery } from "./filters";
import { storeCategories } from "./store-categories";
import type {
  ApiSuccess,
  BrandOption,
  CatalogFilters,
  CatalogMeta,
  Category,
  ProductDetail,
  ProductListItem,
  ProductPage,
} from "./types";

/**
 * Server-side API base URL.
 * Inside Docker Compose the frontend container must reach the backend service name.
 * Browsers keep using NEXT_PUBLIC_API_BASE_URL (localhost).
 */
function getServerApiBaseUrl(): string {
  return (
    process.env.API_INTERNAL_BASE_URL ??
    process.env.NEXT_PUBLIC_API_BASE_URL ??
    "http://localhost:8080/api/v1"
  );
}

// No Next.js data cache: its stale-while-revalidate window would keep serving
// categories and products after an admin hides them. The backend already caches
// these reads in Redis and invalidates them on every visibility change.
function catalogRequest(path: string): Promise<Response> {
  return fetch(`${getServerApiBaseUrl()}${path}`, {
    headers: { Accept: "application/json" },
    cache: "no-store",
  });
}

async function serverGet<T>(path: string): Promise<ApiSuccess<T>> {
  const response = await catalogRequest(path);
  if (!response.ok) {
    throw new Error(`Catalog API ${path} failed with ${response.status}`);
  }
  return (await response.json()) as ApiSuccess<T>;
}

// Deduplicated per request, since the footer, metadata, and page share one result.
export const fetchCategories = cache(async (): Promise<Category[]> => {
  const body = await serverGet<Category[]>("/categories");
  return storeCategories(body.data);
});

// Brand options are filters, not the product list. A brand API failure must not
// take down the catalog page.
export const fetchBrands = cache(async (): Promise<BrandOption[]> => {
  try {
    const body = await serverGet<BrandOption[]>("/brands");
    return storeBrands(body.data);
  } catch {
    return [];
  }
});

export async function fetchProducts(filters: CatalogFilters): Promise<ProductPage> {
  const params = new URLSearchParams();
  const query = catalogFiltersToQuery(filters);
  for (const [key, value] of Object.entries(query)) {
    params.set(key, String(value));
  }
  const body = await serverGet<ProductListItem[]>(`/products?${params.toString()}`);
  const items = Array.isArray(body.data) ? body.data : [];
  const meta: CatalogMeta = body.meta ?? {
    page: 1,
    page_size: 20,
    total_items: items.length,
    total_pages: 1,
  };
  return { items, meta };
}

export const fetchProductBySlug = cache(async (slug: string): Promise<ProductDetail | null> => {
  // encodeURIComponent keeps dots, and fetch would resolve them to another API path.
  if (slug === "." || slug === "..") {
    return null;
  }
  const response = await catalogRequest(`/products/${encodeURIComponent(slug)}`);
  // 400 only happens for a blank slug, which cannot name a product either.
  if (response.status === 404 || response.status === 400) {
    return null;
  }
  if (!response.ok) {
    throw new Error(`Catalog API /products/${slug} failed with ${response.status}`);
  }
  const body = (await response.json()) as ApiSuccess<ProductDetail>;
  return body.data;
});
