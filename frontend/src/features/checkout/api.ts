import { api } from "@/lib/api";

import type { ApiSuccess, CheckoutRequest, CheckoutResponse } from "./types";

export async function createCheckout(payload: CheckoutRequest): Promise<CheckoutResponse> {
  const { data } = await api.post<ApiSuccess<CheckoutResponse>>("/checkout", payload);
  return data.data;
}
