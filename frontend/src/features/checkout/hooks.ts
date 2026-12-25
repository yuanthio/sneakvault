"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { notificationKeys } from "@/features/notification";

import { createCheckout, quoteCheckout } from "./api";
import { checkoutQuoteFingerprint, checkoutRequestPayload, type CheckoutQuoteAddress } from "./quote";
import type { CheckoutItemRequest, CheckoutRequest, CheckoutResponse } from "./types";

export const checkoutKeys = {
  quote: (addressId: string, fingerprint: string) =>
    ["checkout", "quote", addressId, fingerprint] as const,
};

export function useCheckoutMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: CheckoutRequest) => createCheckout(payload),
    onSettled: () => {
      // A failed Snap compensation records a FAILED notification.
      void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
    },
  });
}

export function useCheckoutQuoteQuery(
  address: CheckoutQuoteAddress | null,
  items: CheckoutItemRequest[],
  enabled: boolean,
  couponCode = "",
) {
  const addressId = address?.id ?? "";
  const fingerprint = address ? checkoutQuoteFingerprint(address, items, couponCode) : "";
  return useQuery({
    queryKey: checkoutKeys.quote(addressId, fingerprint),
    queryFn: () => quoteCheckout(checkoutRequestPayload(addressId, items, couponCode)),
    enabled: enabled && Boolean(addressId) && items.length > 0,
    staleTime: 0,
    refetchOnWindowFocus: true,
    retry: false,
  });
}

export type { CheckoutRequest, CheckoutResponse };
