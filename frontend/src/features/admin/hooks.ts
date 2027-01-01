"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { catalogKeys } from "@/features/catalog";
import { notificationKeys } from "@/features/notification";
import { wishlistKeys } from "@/features/wishlist/hooks";
import { getErrorCode } from "@/lib/errors";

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
  decideAdminReturn,
  getAdminReport,
  listAdminCategories,
  listAdminReturns,
  manualAdminRefund,
  receiveAdminReturn,
  retryAdminRefund,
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
import type { AdminCategory, UpsertCategoryPayload, UpsertCouponPayload, UpsertShippingRatePayload } from "./types";
import type { AdminOrderFilters } from "./order-filters";
import type { AdminProductFilters } from "./product-filters";
import type { ReportDateRange } from "./reports";

export const adminKeys = {
  products: (filters: AdminProductFilters) => ["admin", "products", "list", filters] as const,
  product: (id: string) => ["admin", "products", id] as const,
  orders: (page: number, filters: AdminOrderFilters) => ["admin", "orders", page, filters] as const,
  order: (orderNumber: string) => ["admin", "orders", orderNumber] as const,
  dashboard: ["admin", "dashboard"] as const,
  categories: ["admin", "categories"] as const,
  shippingRates: ["admin", "shipping-rates"] as const,
  coupons: ["admin", "coupons"] as const,
  report: (range: ReportDateRange) => ["admin", "reports", range.startDate, range.endDate] as const,
  returns: (status: string, page: number) => ["admin", "returns", status, page] as const,
};

function invalidateCatalog(queryClient: ReturnType<typeof useQueryClient>) {
  void queryClient.invalidateQueries({ queryKey: ["admin", "products"] });
  // Drop idle storefront entries so the next visit uses fresh server data
  // instead of briefly showing items that were just hidden.
  for (const queryKey of [catalogKeys.all, wishlistKeys.all]) {
    queryClient.removeQueries({ queryKey, type: "inactive" });
    void queryClient.invalidateQueries({ queryKey });
  }
}

// Retrying a rejected or throttled request only spends more of the 60/min admin budget.
function retryAdminCatalog(failureCount: number, error: unknown): boolean {
  const code = getErrorCode(error);
  if (code && code !== "internal") {
    return false;
  }
  return failureCount < 1;
}

export function useAdminCategoriesQuery(enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.categories,
    queryFn: listAdminCategories,
    enabled,
    retry: retryAdminCatalog,
  });
}

export function useAdminProductsQuery(filters: AdminProductFilters, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.products(filters),
    queryFn: () => listAdminProducts(filters),
    enabled,
    placeholderData: keepPreviousData,
    retry: retryAdminCatalog,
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
    mutationFn: ({ id, payload }: { id: string; payload: UpsertCategoryPayload }) => updateCategory(id, payload),
    onSuccess: (saved) => {
      // Apply the saved row now, so reopening the form cannot show the old switch state.
      queryClient.setQueryData<AdminCategory[]>(adminKeys.categories, (current) =>
        current?.map((category) => (category.id === saved.id ? saved : category)),
      );
      void queryClient.invalidateQueries({ queryKey: adminKeys.categories });
      invalidateCatalog(queryClient);
    },
    onError: (error) => {
      if (getErrorCode(error) === "not_found") {
        void queryClient.invalidateQueries({ queryKey: adminKeys.categories });
      }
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

export function useAdminReturnsQuery(status: string, page: number, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.returns(status, page),
    queryFn: () => listAdminReturns(status, page),
    enabled,
    staleTime: 0,
    refetchOnMount: "always",
    placeholderData: keepPreviousData,
  });
}

function invalidateReturnQueues(queryClient: ReturnType<typeof useQueryClient>) {
  void queryClient.invalidateQueries({ queryKey: ["admin", "returns"] });
  void queryClient.invalidateQueries({ queryKey: ["admin", "reports"] });
  void queryClient.invalidateQueries({ queryKey: adminKeys.dashboard });
  void queryClient.invalidateQueries({ queryKey: catalogKeys.all });
  void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
}

export function useDecideAdminReturnMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      payload,
    }: {
      id: string;
      payload: { status: "APPROVED" | "REJECTED"; admin_note?: string };
    }) => decideAdminReturn(id, payload),
    onSuccess: () => invalidateReturnQueues(queryClient),
  });
}

export function useReceiveAdminReturnMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      items,
    }: {
      id: string;
      items: Array<{ return_item_id: string; is_resellable: boolean }>;
    }) => receiveAdminReturn(id, items),
    onSuccess: () => invalidateReturnQueues(queryClient),
  });
}

export function useRetryAdminRefundMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: retryAdminRefund,
    onSuccess: () => invalidateReturnQueues(queryClient),
  });
}

export function useManualAdminRefundMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, manualReference }: { id: string; manualReference?: string }) =>
      manualAdminRefund(id, manualReference ?? ""),
    onSuccess: () => invalidateReturnQueues(queryClient),
  });
}
