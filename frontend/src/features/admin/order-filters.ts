import { ORDER_STATUSES, type OrderStatus } from "@/features/orders/status";

export const ADMIN_ORDER_STATUSES = ORDER_STATUSES;

export type AdminOrderStatus = OrderStatus;

export type AdminOrderFilters = {
  status: string;
  orderNumber: string;
};

export function isAdminOrderStatus(value: string): value is AdminOrderStatus {
  return (ADMIN_ORDER_STATUSES as readonly string[]).includes(value);
}

export function parseAdminOrderFilters(input: {
  status?: string | null;
  orderNumber?: string | null;
}): AdminOrderFilters {
  const status = (input.status ?? "").trim().toUpperCase();
  const orderNumber = (input.orderNumber ?? "").trim();
  return {
    status: isAdminOrderStatus(status) ? status : "",
    orderNumber,
  };
}

export function buildAdminOrdersPath(
  page: number,
  pageSize: number,
  filters: AdminOrderFilters,
): string {
  const params = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
  });
  if (filters.status) {
    params.set("status", filters.status);
  }
  if (filters.orderNumber) {
    params.set("order_number", filters.orderNumber);
  }
  return `/admin/orders?${params.toString()}`;
}
