import { api } from "@/lib/api";

import type { ApiSuccess, CatalogMeta, Category, ProductDetail } from "@/features/catalog";
import type { OrderDetail, OrderSummary } from "@/features/orders";

import { buildAdminOrdersPath, type AdminOrderFilters } from "./order-filters";
import { buildAdminReportsPath, type ReportDateRange } from "./reports";
import type {
  AdminDashboard,
  AdminProductDetail,
  AdminProductListItem,
  AdminReport,
  Coupon,
  ShippingRate,
  UpsertCouponPayload,
  UpsertShippingRatePayload,
} from "./types";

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

export async function setPrimaryProductImage(productId: string, imageId: string): Promise<void> {
  await api.put(`/admin/products/${productId}/images/${imageId}/primary`);
}

export async function reactivateProduct(id: string): Promise<void> {
  const detail = await getAdminProduct(id);
  await updateProduct(id, {
    category_id: detail.product.category_id,
    name: detail.product.name,
    slug: detail.product.slug,
    brand: detail.product.brand,
    description: detail.product.description,
    base_price: detail.product.base_price,
    is_active: true,
  });
}

export async function getAdminDashboard(): Promise<AdminDashboard> {
  const { data } = await api.get<ApiSuccess<AdminDashboard>>("/admin/dashboard");
  return data.data;
}

export async function listAdminOrders(
  page = 1,
  pageSize = 20,
  filters: AdminOrderFilters = { status: "", orderNumber: "" },
): Promise<{ items: OrderSummary[]; meta?: CatalogMeta }> {
  const { data } = await api.get<ApiSuccess<OrderSummary[]> & { meta?: CatalogMeta }>(
    buildAdminOrdersPath(page, pageSize, filters),
  );
  return { items: data.data, meta: data.meta };
}

export async function getAdminOrder(orderNumber: string): Promise<OrderDetail> {
  const { data } = await api.get<ApiSuccess<OrderDetail>>(
    `/admin/orders/${encodeURIComponent(orderNumber)}`,
  );
  return data.data;
}

export async function updateAdminOrderFulfillment(
  orderNumber: string,
  payload: { status: "PROCESSING" | "SHIPPED" | "DELIVERED"; tracking_number?: string },
): Promise<OrderDetail> {
  const { data } = await api.put<ApiSuccess<OrderDetail>>(
    `/admin/orders/${encodeURIComponent(orderNumber)}/fulfillment`,
    payload,
  );
  return data.data;
}

export async function listAdminShippingRates(): Promise<ShippingRate[]> {
  const { data } = await api.get<ApiSuccess<ShippingRate[]>>("/admin/shipping-rates");
  return data.data;
}

export async function createAdminShippingRate(
  payload: UpsertShippingRatePayload,
): Promise<ShippingRate> {
  const { data } = await api.post<ApiSuccess<ShippingRate>>("/admin/shipping-rates", payload);
  return data.data;
}

export async function updateAdminShippingRate(
  id: string,
  payload: UpsertShippingRatePayload,
): Promise<ShippingRate> {
  const { data } = await api.put<ApiSuccess<ShippingRate>>(
    `/admin/shipping-rates/${encodeURIComponent(id)}`,
    payload,
  );
  return data.data;
}

export async function deleteAdminShippingRate(id: string): Promise<void> {
  await api.delete(`/admin/shipping-rates/${encodeURIComponent(id)}`);
}

export async function listAdminCoupons(): Promise<Coupon[]> {
  const { data } = await api.get<ApiSuccess<Coupon[]>>("/admin/coupons");
  return data.data;
}

export async function createAdminCoupon(payload: UpsertCouponPayload): Promise<Coupon> {
  const { data } = await api.post<ApiSuccess<Coupon>>("/admin/coupons", payload);
  return data.data;
}

export async function updateAdminCoupon(id: string, payload: UpsertCouponPayload): Promise<Coupon> {
  const { data } = await api.put<ApiSuccess<Coupon>>(
    `/admin/coupons/${encodeURIComponent(id)}`,
    payload,
  );
  return data.data;
}

export async function getAdminReport(range: ReportDateRange): Promise<AdminReport> {
  const { data } = await api.get<ApiSuccess<AdminReport>>(buildAdminReportsPath(range));
  return {
    ...data.data,
    top_products: data.data.top_products ?? [],
    sold_out_sizes: data.data.sold_out_sizes ?? [],
  };
}
