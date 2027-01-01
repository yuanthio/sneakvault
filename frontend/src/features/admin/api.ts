import { api } from "@/lib/api";

import type { ApiSuccess, CatalogMeta, ProductDetail } from "@/features/catalog";
import type { OrderDetail, OrderSummary, ReturnRequest } from "@/features/orders";
import { adminReturnsPath } from "@/features/orders/returns";

import { buildAdminOrdersPath, type AdminOrderFilters } from "./order-filters";
import { buildAdminProductsApiPath, type AdminProductFilters } from "./product-filters";
import { buildAdminReportsPath, type ReportDateRange } from "./reports";
import type {
  AdminCategory,
  AdminDashboard,
  AdminProductDetail,
  AdminProductListItem,
  AdminReport,
  Coupon,
  ShippingRate,
  UpsertCategoryPayload,
  UpsertCouponPayload,
  UpsertShippingRatePayload,
} from "./types";

export async function listAdminCategories(): Promise<AdminCategory[]> {
  const { data } = await api.get<ApiSuccess<AdminCategory[]>>("/admin/categories");
  return Array.isArray(data.data) ? data.data : [];
}

export async function createCategory(payload: UpsertCategoryPayload): Promise<AdminCategory> {
  const { data } = await api.post<ApiSuccess<AdminCategory>>("/admin/categories", payload);
  return data.data;
}

export async function updateCategory(id: string, payload: UpsertCategoryPayload): Promise<AdminCategory> {
  const { data } = await api.put<ApiSuccess<AdminCategory>>(
    `/admin/categories/${encodeURIComponent(id)}`,
    payload,
  );
  return data.data;
}

export async function deleteCategory(id: string): Promise<void> {
  await api.delete(`/admin/categories/${encodeURIComponent(id)}`);
}

export async function listAdminProducts(
  filters: AdminProductFilters,
): Promise<{ items: AdminProductListItem[]; meta?: CatalogMeta }> {
  const { data } = await api.get<ApiSuccess<AdminProductListItem[]>>(buildAdminProductsApiPath(filters));
  return { items: Array.isArray(data.data) ? data.data : [], meta: data.meta };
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
    refund_amount: data.data.refund_amount ?? 0,
    net_revenue: data.data.net_revenue ?? data.data.revenue - (data.data.refund_amount ?? 0),
    top_products: data.data.top_products ?? [],
    sold_out_sizes: data.data.sold_out_sizes ?? [],
  };
}

export async function listAdminReturns(
  status: string,
  page: number,
): Promise<{ items: ReturnRequest[]; meta?: { page: number; page_size: number; total_items: number; total_pages: number } }> {
  const { data } = await api.get<ApiSuccess<ReturnRequest[]>>(adminReturnsPath(status, page));
  return { items: data.data, meta: data.meta };
}

export async function decideAdminReturn(
  id: string,
  payload: { status: "APPROVED" | "REJECTED"; admin_note?: string },
): Promise<ReturnRequest> {
  const { data } = await api.put<ApiSuccess<ReturnRequest>>(`/admin/returns/${encodeURIComponent(id)}`, payload);
  return data.data;
}

export async function receiveAdminReturn(
  id: string,
  items: Array<{ return_item_id: string; is_resellable: boolean }>,
): Promise<ReturnRequest> {
  const { data } = await api.post<ApiSuccess<ReturnRequest>>(`/admin/returns/${encodeURIComponent(id)}/receive`, {
    items,
  });
  return data.data;
}

export async function retryAdminRefund(id: string): Promise<ReturnRequest> {
  const { data } = await api.post<ApiSuccess<ReturnRequest>>(
    `/admin/returns/${encodeURIComponent(id)}/refund/retry`,
  );
  return data.data;
}

export async function manualAdminRefund(id: string, manualReference = ""): Promise<ReturnRequest> {
  const { data } = await api.post<ApiSuccess<ReturnRequest>>(
    `/admin/returns/${encodeURIComponent(id)}/refund/manual`,
    { manual_reference: manualReference },
  );
  return data.data;
}
