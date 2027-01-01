"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { catalogKeys } from "@/features/catalog";
import { notificationKeys } from "@/features/notification";

import { cancelOrder, createOrderReturn, getOrder, listOrderReturns, listOrders } from "./api";
import type { CreateReturnPayload } from "./returns";

export const orderKeys = {
  all: ["orders"] as const,
  list: (page: number) => [...orderKeys.all, "list", page] as const,
  detail: (orderNumber: string) => [...orderKeys.all, "detail", orderNumber] as const,
  returns: (orderNumber: string) => [...orderKeys.all, "returns", orderNumber] as const,
};

const latestOrderQuery = {
  // Opening, reloading, or returning to the tab must hit GET so PENDING rows can reconcile.
  staleTime: 0,
  refetchOnMount: "always" as const,
  refetchOnWindowFocus: true,
};

export function useOrdersQuery(page: number, enabled: boolean) {
  return useQuery({
    queryKey: orderKeys.list(page),
    queryFn: () => listOrders(page),
    enabled,
    ...latestOrderQuery,
  });
}

export function useOrderDetailQuery(orderNumber: string, enabled: boolean) {
  return useQuery({
    queryKey: orderKeys.detail(orderNumber),
    queryFn: () => getOrder(orderNumber),
    enabled: enabled && Boolean(orderNumber),
    ...latestOrderQuery,
  });
}

export function useOrderReturnsQuery(orderNumber: string, enabled: boolean) {
  return useQuery({
    queryKey: orderKeys.returns(orderNumber),
    queryFn: () => listOrderReturns(orderNumber),
    enabled: enabled && Boolean(orderNumber),
    staleTime: 0,
    refetchOnMount: "always",
    refetchOnWindowFocus: true,
  });
}

export function useCreateOrderReturnMutation(orderNumber: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateReturnPayload) => createOrderReturn(orderNumber, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: orderKeys.returns(orderNumber) });
      void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
    },
  });
}

export function useCancelOrderMutation(orderNumber: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => cancelOrder(orderNumber),
    onSuccess: (order) => {
      queryClient.setQueryData(orderKeys.detail(orderNumber), order);
      void queryClient.invalidateQueries({ queryKey: orderKeys.all });
      // Cancel restores reserved size stock, so catalog availability must refresh.
      void queryClient.invalidateQueries({ queryKey: catalogKeys.all });
      void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
    },
  });
}
