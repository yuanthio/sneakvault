"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { catalogKeys } from "@/features/catalog";
import { listCategories } from "@/features/catalog/api";
import { notificationKeys } from "@/features/notification";

import {
  createAdminCoupon,
  createAdminShippingRate,
  createCategory,
  createProduct,
  createVariant,
  deactivateProduct,
  deleteAdminShippingRate,
  deleteCategory,
  deleteProductImage,
  getAdminDashboard,
  getAdminOrder,
  getAdminProduct,
  getAdminReport,
  listAdminCoupons,
  listAdminOrders,
  listAdminProducts,
  listAdminShippingRates,
  reactivateProduct,
  setPrimaryProductImage,
  updateAdminCoupon,
  updateAdminShippingRate,
  updateCategory,
  updateProduct,
  updateAdminOrderFulfillment,
  updateVariant,
  uploadProductImage,
} from "./api";
import type { UpsertCouponPayload, UpsertShippingRatePayload } from "./types";
import type { AdminOrderFilters } from "./order-filters";
import type { ReportDateRange } from "./reports";

export const adminKeys = {
  products: (page: number) => ["admin", "products", page] as const,
  product: (id: string) => ["admin", "products", id] as const,
  orders: (page: number, filters: AdminOrderFilters) => ["admin", "orders", page, filters] as const,
  order: (orderNumber: string) => ["admin", "orders", orderNumber] as const,
  dashboard: ["admin", "dashboard"] as const,
  categories: ["admin", "categories"] as const,
  shippingRates: ["admin", "shipping-rates"] as const,
  coupons: ["admin", "coupons"] as const,
  report: (range: ReportDateRange) => ["admin", "reports", range.startDate, range.endDate] as const,
};

function invalidateCatalog(queryClient: ReturnType<typeof useQueryClient>) {
  void queryClient.invalidateQueries({ queryKey: ["admin", "products"] });
  void queryClient.invalidateQueries({ queryKey: catalogKeys.all });
}

export function useAdminCategoriesQuery(enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.categories,
    queryFn: listCategories,
    enabled,
  });
}

export function useAdminProductsQuery(page: number, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.products(page),
    queryFn: () => listAdminProducts(page),
    enabled,
  });
}

export function useAdminProductQuery(id: string, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.product(id),
    queryFn: () => getAdminProduct(id),
    enabled: enabled && Boolean(id),
  });
}

export function useAdminDashboardQuery(enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.dashboard,
    queryFn: getAdminDashboard,
    enabled,
    // Status cards must match the latest order list after payment scans or fulfillment.
    staleTime: 0,
    refetchOnMount: "always",
    refetchOnWindowFocus: true,
  });
}

const latestAdminOrderQuery = {
  // Admin order screens must not keep a 60s cache after the periodic payment scan updates status.
  staleTime: 0,
  refetchOnMount: "always" as const,
  refetchOnWindowFocus: true,
};

export function useAdminOrdersQuery(page: number, filters: AdminOrderFilters, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.orders(page, filters),
    queryFn: () => listAdminOrders(page, 20, filters),
    enabled,
    ...latestAdminOrderQuery,
  });
}

export function useAdminOrderQuery(orderNumber: string, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.order(orderNumber),
    queryFn: () => getAdminOrder(orderNumber),
    enabled: enabled && Boolean(orderNumber),
    // Admin detail also reconciles a PENDING Midtrans payment on read.
    ...latestAdminOrderQuery,
  });
}

export function useUpdateAdminOrderFulfillmentMutation(orderNumber: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { status: "PROCESSING" | "SHIPPED" | "DELIVERED"; tracking_number?: string }) =>
      updateAdminOrderFulfillment(orderNumber, payload),
    onSuccess: (order) => {
      queryClient.setQueryData(adminKeys.order(orderNumber), order);
      void queryClient.invalidateQueries({ queryKey: ["admin", "orders"] });
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
      void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
    },
  });
}

export function useCreateCategoryMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createCategory,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.categories });
      invalidateCatalog(queryClient);
    },
  });
}

export function useUpdateCategoryMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: { name: string; slug?: string; description?: string } }) =>
      updateCategory(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.categories });
      invalidateCatalog(queryClient);
    },
  });
}

export function useDeleteCategoryMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deleteCategory,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.categories });
      invalidateCatalog(queryClient);
    },
  });
}

export function useCreateProductMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createProduct,
    onSuccess: () => {
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
    },
  });
}

export function useUpdateProductMutation(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: Record<string, unknown>) => updateProduct(id, payload),
    onSuccess: () => {
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(id) });
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
    },
  });
}

export function useDeactivateProductMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deactivateProduct,
    onSuccess: () => {
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
    },
  });
}

export function useReactivateProductMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: reactivateProduct,
    onSuccess: (_data, productId) => {
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(productId) });
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
    },
  });
}

export function useCreateVariantMutation(productId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: { size: string; sku: string; stock: number; price_override?: number | null }) =>
      createVariant(productId, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(productId) });
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
    },
  });
}

export function useUpdateVariantMutation(productId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      variantId,
      payload,
    }: {
      variantId: string;
      payload: { size: string; sku: string; stock: number; price_override?: number | null };
    }) => updateVariant(variantId, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(productId) });
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
    },
  });
}

export function useUploadImageMutation(productId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ file, isPrimary }: { file: File; isPrimary: boolean }) =>
      uploadProductImage(productId, file, isPrimary),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(productId) });
      invalidateCatalog(queryClient);
    },
  });
}

export function useDeleteImageMutation(productId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (imageId: string) => deleteProductImage(productId, imageId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(productId) });
      invalidateCatalog(queryClient);
    },
  });
}

export function useSetPrimaryImageMutation(productId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (imageId: string) => setPrimaryProductImage(productId, imageId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(productId) });
      invalidateCatalog(queryClient);
    },
  });
}

export function useAdminShippingRatesQuery(enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.shippingRates,
    queryFn: listAdminShippingRates,
    enabled,
  });
}

export function useCreateShippingRateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createAdminShippingRate,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.shippingRates });
    },
  });
}

export function useUpdateShippingRateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpsertShippingRatePayload }) =>
      updateAdminShippingRate(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.shippingRates });
    },
  });
}

export function useDeleteShippingRateMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deleteAdminShippingRate,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.shippingRates });
    },
  });
}

export function useAdminCouponsQuery(enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.coupons,
    queryFn: listAdminCoupons,
    enabled,
  });
}

export function useCreateCouponMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createAdminCoupon,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.coupons });
    },
  });
}

export function useUpdateCouponMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: UpsertCouponPayload }) =>
      updateAdminCoupon(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: adminKeys.coupons });
    },
  });
}

export function useAdminReportQuery(range: ReportDateRange | null, enabled: boolean) {
  return useQuery({
    queryKey: range ? adminKeys.report(range) : ["admin", "reports", "idle"],
    queryFn: () => getAdminReport(range as ReportDateRange),
    enabled: enabled && range !== null,
    staleTime: 0,
    refetchOnMount: "always",
  });
}
