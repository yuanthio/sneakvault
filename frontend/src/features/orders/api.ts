import { api } from "@/lib/api";

import type { CreateReturnPayload, ReturnRequest } from "./returns";
import type { ApiSuccess, OrderDetail, OrderMeta, OrderSummary } from "./types";

export async function listOrders(page = 1, pageSize = 20): Promise<{ items: OrderSummary[]; meta?: OrderMeta }> {
  const { data } = await api.get<ApiSuccess<OrderSummary[]>>(`/orders?page=${page}&page_size=${pageSize}`);
  return { items: data.data, meta: data.meta };
}

export async function getOrder(orderNumber: string): Promise<OrderDetail> {
  const { data } = await api.get<ApiSuccess<OrderDetail>>(
    `/orders/${encodeURIComponent(orderNumber)}`,
  );
  return data.data;
}

export async function cancelOrder(orderNumber: string): Promise<OrderDetail> {
  const { data } = await api.post<ApiSuccess<OrderDetail>>(
    `/orders/${encodeURIComponent(orderNumber)}/cancel`,
  );
  return data.data;
}

export async function listOrderReturns(orderNumber: string): Promise<ReturnRequest[]> {
  const { data } = await api.get<ApiSuccess<ReturnRequest[]>>(
    `/orders/${encodeURIComponent(orderNumber)}/returns`,
  );
  return data.data;
}

export async function createOrderReturn(
  orderNumber: string,
  payload: CreateReturnPayload,
): Promise<ReturnRequest> {
  const { data } = await api.post<ApiSuccess<ReturnRequest>>(
    `/orders/${encodeURIComponent(orderNumber)}/returns`,
    payload,
  );
  return data.data;
}
