"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { getProductBySlug, listCategories, listProducts } from "./api";
import { catalogInitialData } from "./filters";
import type { CatalogFilters, ProductPage } from "./types";

export const catalogKeys = {
  all: ["catalog"] as const,
  categories: () => [...catalogKeys.all, "categories"] as const,
  products: (filters: CatalogFilters) => [...catalogKeys.all, "products", filters] as const,
  product: (slug: string) => [...catalogKeys.all, "product", slug] as const,
};

export function useCategoriesQuery(initialData?: Awaited<ReturnType<typeof listCategories>>) {
  return useQuery({
    queryKey: catalogKeys.categories(),
    queryFn: listCategories,
    initialData,
    staleTime: 5 * 60_000,
  });
}

export function useProductsQuery(
  filters: CatalogFilters,
  initialData?: ProductPage,
  initialFilters?: CatalogFilters,
) {
  return useQuery({
    queryKey: catalogKeys.products(filters),
    queryFn: () => listProducts(filters),
    initialData: initialFilters ? catalogInitialData(filters, initialFilters, initialData) : undefined,
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  });
}

export function useProductDetailQuery(slug: string, initialData?: Awaited<ReturnType<typeof getProductBySlug>>) {
  return useQuery({
    queryKey: catalogKeys.product(slug),
    queryFn: () => getProductBySlug(slug),
    initialData,
    staleTime: 60_000,
    enabled: Boolean(slug),
  });
}
