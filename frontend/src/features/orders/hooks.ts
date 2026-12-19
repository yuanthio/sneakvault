"use client";

import { useQuery } from "@tanstack/react-query";

import { getOrder, listOrders } from "./api";

export const orderKeys = {
  all: ["orders"] as const,
  list: (page: number) => [...orderKeys.all, "list", page] as const,
  detail: (orderNumber: string) => [...orderKeys.all, "detail", orderNumber] as const,
};

export function useOrdersQuery(page: number, enabled: boolean) {
  return useQuery({
    queryKey: orderKeys.list(page),
    queryFn: () => listOrders(page),
    enabled,
    staleTime: 30_000,
  });
}

export function useOrderDetailQuery(orderNumber: string, enabled: boolean) {
  return useQuery({
    queryKey: orderKeys.detail(orderNumber),
    queryFn: () => getOrder(orderNumber),
    enabled: enabled && Boolean(orderNumber),
    staleTime: 15_000,
  });
}
