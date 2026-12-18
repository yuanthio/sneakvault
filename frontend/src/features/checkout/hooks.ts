"use client";

import { useMutation } from "@tanstack/react-query";

import { createCheckout } from "./api";
import type { CheckoutRequest, CheckoutResponse } from "./types";

export function useCheckoutMutation() {
  return useMutation({
    mutationFn: (payload: CheckoutRequest) => createCheckout(payload),
  });
}

export type { CheckoutRequest, CheckoutResponse };
