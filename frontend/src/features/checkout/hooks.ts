"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";

import { notificationKeys } from "@/features/notification";

import { createCheckout } from "./api";
import type { CheckoutRequest, CheckoutResponse } from "./types";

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

export type { CheckoutRequest, CheckoutResponse };
