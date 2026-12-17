import { catalogFiltersToQuery } from "./filters";
import type {
  ApiSuccess,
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

async function serverGet<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${getServerApiBaseUrl()}${path}`, {
    ...init,
    headers: {
      Accept: "application/json",
      ...(init?.headers ?? {}),
    },
    next: { revalidate: 60 },
  });

  if (!response.ok) {
    throw new Error(`Catalog API ${path} failed with ${response.status}`);
  }

  const body = (await response.json()) as ApiSuccess<T>;
  return body.data;
}

async function serverGetWithMeta(
  path: string,
  init?: RequestInit,
): Promise<{ data: ProductListItem[]; meta: CatalogMeta }> {
  const response = await fetch(`${getServerApiBaseUrl()}${path}`, {
    ...init,
    headers: {
      Accept: "application/json",
      ...(init?.headers ?? {}),
    },
    next: { revalidate: 60 },
  });

  if (!response.ok) {
    throw new Error(`Catalog API ${path} failed with ${response.status}`);
  }

  const body = (await response.json()) as ApiSuccess<ProductListItem[]>;
  return {
    data: body.data,
    meta: body.meta ?? {
      page: 1,
      page_size: 20,
      total_items: body.data.length,
      total_pages: 1,
    },
  };
}

export async function fetchCategories(): Promise<Category[]> {
  return serverGet<Category[]>("/categories");
}

export async function fetchProducts(filters: CatalogFilters): Promise<ProductPage> {
  const params = new URLSearchParams();
  const query = catalogFiltersToQuery(filters);
  for (const [key, value] of Object.entries(query)) {
    params.set(key, String(value));
  }
  const result = await serverGetWithMeta(`/products?${params.toString()}`);
  return { items: result.data, meta: result.meta };
}

export async function fetchProductBySlug(slug: string): Promise<ProductDetail | null> {
  const response = await fetch(`${getServerApiBaseUrl()}/products/${encodeURIComponent(slug)}`, {
    headers: { Accept: "application/json" },
    next: { revalidate: 60 },
  });
  if (response.status === 404) {
    return null;
  }
  if (!response.ok) {
    throw new Error(`Catalog API /products/${slug} failed with ${response.status}`);
  }
  const body = (await response.json()) as ApiSuccess<ProductDetail>;
  return body.data;
}
