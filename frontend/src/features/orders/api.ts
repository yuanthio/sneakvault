import { api } from "@/lib/api";

import type { ApiSuccess, OrderDetail, OrderSummary } from "./types";

export async function listOrders(): Promise<OrderSummary[]> {
  const { data } = await api.get<ApiSuccess<OrderSummary[]>>("/orders");
  return data.data;
}

export async function getOrder(orderNumber: string): Promise<OrderDetail> {
  const { data } = await api.get<ApiSuccess<OrderDetail>>(
    `/orders/${encodeURIComponent(orderNumber)}`,
  );
  return data.data;
}
