"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { catalogKeys } from "@/features/catalog";
import { listCategories } from "@/features/catalog/api";

import {
  createCategory,
  createProduct,
  createVariant,
  deactivateProduct,
  deleteCategory,
  deleteProductImage,
  getAdminProduct,
  listAdminOrders,
  listAdminProducts,
  updateCategory,
  updateProduct,
  updateVariant,
  uploadProductImage,
} from "./api";

export const adminKeys = {
  products: (page: number) => ["admin", "products", page] as const,
  product: (id: string) => ["admin", "products", id] as const,
  orders: (page: number) => ["admin", "orders", page] as const,
  categories: ["admin", "categories"] as const,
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

export function useAdminOrdersQuery(page: number, enabled: boolean) {
  return useQuery({
    queryKey: adminKeys.orders(page),
    queryFn: () => listAdminOrders(page),
    enabled,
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
    onSuccess: () => invalidateCatalog(queryClient),
  });
}

export function useUpdateProductMutation(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: Record<string, unknown>) => updateProduct(id, payload),
    onSuccess: () => {
      invalidateCatalog(queryClient);
      void queryClient.invalidateQueries({ queryKey: adminKeys.product(id) });
    },
  });
}

export function useDeactivateProductMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deactivateProduct,
    onSuccess: () => invalidateCatalog(queryClient),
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
