import { api } from "@/lib/api";

import { storeBrands } from "./brands";
import { catalogFiltersToQuery } from "./filters";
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

export async function listCategories(): Promise<Category[]> {
  const { data } = await api.get<ApiSuccess<Category[]>>("/categories");
  return data.data;
}

export async function listBrands(): Promise<BrandOption[]> {
  const { data } = await api.get<ApiSuccess<BrandOption[]>>("/brands");
  return storeBrands(data.data);
}

export async function listProducts(filters: CatalogFilters): Promise<ProductPage> {
  const { data } = await api.get<ApiSuccess<ProductListItem[]>>("/products", {
    params: catalogFiltersToQuery(filters),
  });
  const meta: CatalogMeta = data.meta ?? {
    page: filters.page,
    page_size: filters.pageSize,
    total_items: data.data.length,
    total_pages: 1,
  };
  return { items: data.data, meta };
}

export async function getProductBySlug(slug: string): Promise<ProductDetail> {
  const { data } = await api.get<ApiSuccess<ProductDetail>>(`/products/${encodeURIComponent(slug)}`);
  return data.data;
}
