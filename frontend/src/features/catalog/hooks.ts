"use client";

import { keepPreviousData, useQuery, useQueryClient, type QueryKey } from "@tanstack/react-query";
import { useEffect } from "react";

import { getErrorCode } from "@/lib/errors";

import { getProductBySlug, listBrands, listCategories, listProducts } from "./api";
import { catalogInitialData } from "./filters";
import type { BrandOption, CatalogFilters, ProductPage } from "./types";

export const catalogKeys = {
  all: ["catalog"] as const,
  categories: () => [...catalogKeys.all, "categories"] as const,
  brands: () => [...catalogKeys.all, "brands"] as const,
  products: (filters: CatalogFilters) => [...catalogKeys.all, "products", filters] as const,
  product: (slug: string) => [...catalogKeys.all, "product", slug] as const,
};

export function isCatalogNotFound(error: unknown): boolean {
  return getErrorCode(error) === "not_found";
}

/**
 * TanStack Query ignores initialData once a key is cached. When a fresh server
 * render disagrees with that cache, refetch so hidden items do not linger.
 * Refetching (instead of copying) keeps an old back-navigation snapshot from
 * overwriting newer client data.
 */
function useRevalidateOnServerData(queryKey: QueryKey, serverData: unknown) {
  const queryClient = useQueryClient();
  const serializedKey = JSON.stringify(queryKey);

  useEffect(() => {
    if (serverData === undefined) {
      return;
    }
    const key = JSON.parse(serializedKey) as QueryKey;
    const cached = queryClient.getQueryData(key);
    if (cached === undefined || cached === serverData || JSON.stringify(cached) === JSON.stringify(serverData)) {
      return;
    }
    void queryClient.invalidateQueries({ queryKey: key, exact: true }, { cancelRefetch: false });
  }, [queryClient, serializedKey, serverData]);
}

export function useCategoriesQuery(initialData?: Awaited<ReturnType<typeof listCategories>>) {
  const query = useQuery({
    queryKey: catalogKeys.categories(),
    queryFn: listCategories,
    initialData,
    staleTime: 60_000,
  });
  useRevalidateOnServerData(catalogKeys.categories(), initialData);
  return query;
}

export function useBrandsQuery(initialData?: BrandOption[]) {
  const query = useQuery({
    queryKey: catalogKeys.brands(),
    queryFn: listBrands,
    initialData,
    staleTime: 60_000,
  });
  useRevalidateOnServerData(catalogKeys.brands(), initialData);
  return query;
}

export function useProductsQuery(
  filters: CatalogFilters,
  initialData?: ProductPage,
  initialFilters?: CatalogFilters,
) {
  const serverData = initialFilters ? catalogInitialData(filters, initialFilters, initialData) : undefined;
  const query = useQuery({
    queryKey: catalogKeys.products(filters),
    queryFn: () => listProducts(filters),
    initialData: serverData,
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  });
  useRevalidateOnServerData(catalogKeys.products(filters), serverData);
  return query;
}

export function useProductDetailQuery(slug: string, initialData?: Awaited<ReturnType<typeof getProductBySlug>>) {
  const query = useQuery({
    queryKey: catalogKeys.product(slug),
    queryFn: () => getProductBySlug(slug),
    initialData,
    staleTime: 60_000,
    enabled: Boolean(slug),
    retry: (failureCount, error) => !isCatalogNotFound(error) && failureCount < 1,
  });
  useRevalidateOnServerData(catalogKeys.product(slug), initialData);
  return query;
}
