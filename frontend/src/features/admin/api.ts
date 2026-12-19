import { api } from "@/lib/api";

import type { ApiSuccess, CatalogMeta, Category, ProductDetail } from "@/features/catalog";
import type { OrderSummary } from "@/features/orders";

import type { AdminProductDetail, AdminProductListItem } from "./types";

export async function createCategory(payload: {
  name: string;
  slug?: string;
  description?: string;
}): Promise<Category> {
  const { data } = await api.post<ApiSuccess<Category>>("/admin/categories", payload);
  return data.data;
}

export async function updateCategory(
  id: string,
  payload: { name: string; slug?: string; description?: string },
): Promise<Category> {
  const { data } = await api.put<ApiSuccess<Category>>(`/admin/categories/${id}`, payload);
  return data.data;
}

export async function deleteCategory(id: string): Promise<void> {
  await api.delete(`/admin/categories/${id}`);
}

export async function listAdminProducts(page = 1, pageSize = 20): Promise<{ items: AdminProductListItem[]; meta?: CatalogMeta }> {
  const { data } = await api.get<ApiSuccess<AdminProductListItem[]> & { meta?: CatalogMeta }>(
    `/admin/products?page=${page}&page_size=${pageSize}`,
  );
  return { items: data.data, meta: data.meta };
}

export async function getAdminProduct(id: string): Promise<AdminProductDetail> {
  const { data } = await api.get<ApiSuccess<AdminProductDetail>>(`/admin/products/${id}`);
  return data.data;
}

export async function createProduct(payload: Record<string, unknown>): Promise<ProductDetail> {
  const { data } = await api.post<ApiSuccess<ProductDetail>>("/admin/products", payload);
  return data.data;
}

export async function updateProduct(id: string, payload: Record<string, unknown>): Promise<ProductDetail> {
  const { data } = await api.put<ApiSuccess<ProductDetail>>(`/admin/products/${id}`, payload);
  return data.data;
}

export async function deactivateProduct(id: string): Promise<void> {
  await api.delete(`/admin/products/${id}`);
}

export async function createVariant(
  productId: string,
  payload: { size: string; sku: string; stock: number; price_override?: number | null },
): Promise<void> {
  await api.post(`/admin/products/${productId}/variants`, payload);
}

export async function updateVariant(
  variantId: string,
  payload: { size: string; sku: string; stock: number; price_override?: number | null },
): Promise<void> {
  await api.put(`/admin/variants/${variantId}`, payload);
}

export async function uploadProductImage(productId: string, file: File, isPrimary: boolean): Promise<void> {
  const form = new FormData();
  form.append("file", file);
  form.append("is_primary", isPrimary ? "true" : "false");
  await api.post(`/admin/products/${productId}/images`, form, {
    transformRequest: [
      (data, headers) => {
        if (headers) {
          delete headers["Content-Type"];
        }
        return data;
      },
    ],
  });
}

export async function deleteProductImage(productId: string, imageId: string): Promise<void> {
  await api.delete(`/admin/products/${productId}/images/${imageId}`);
}

export async function listAdminOrders(page = 1, pageSize = 20): Promise<{ items: OrderSummary[]; meta?: CatalogMeta }> {
  const { data } = await api.get<ApiSuccess<OrderSummary[]> & { meta?: CatalogMeta }>(
    `/admin/orders?page=${page}&page_size=${pageSize}`,
  );
  return { items: data.data, meta: data.meta };
}
