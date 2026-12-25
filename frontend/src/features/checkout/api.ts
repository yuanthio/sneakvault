import { api } from "@/lib/api";

import type { ApiSuccess, CheckoutQuoteResponse, CheckoutRequest, CheckoutResponse } from "./types";

export async function createCheckout(payload: CheckoutRequest): Promise<CheckoutResponse> {
  const { data } = await api.post<ApiSuccess<CheckoutResponse>>("/checkout", payload);
  return data.data;
}

export async function quoteCheckout(payload: CheckoutRequest): Promise<CheckoutQuoteResponse> {
  const { data } = await api.post<ApiSuccess<CheckoutQuoteResponse>>("/checkout/quote", payload);
  return data.data;
}
