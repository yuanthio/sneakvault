import { orderStatusLabel } from "@/features/orders/status";

import {
  ADMIN_ORDER_STATUSES,
  parseAdminOrderFilters,
  type AdminOrderStatus,
} from "./order-filters";
import { defaultReportRange, type ReportDateRange } from "./reports";
import { LOW_STOCK_THRESHOLD } from "./stock";
import type { LowStockVariant } from "./types";

export const LOW_STOCK_CHART_LIMIT = 8;

export type OrderStatusChartRow = {
  status: AdminOrderStatus;
  label: string;
  count: number;
  fill: string;
};

export const ORDER_STATUS_CHART_COLORS: Record<AdminOrderStatus, string> = {
  PENDING: "var(--chart-2)",
  PAID: "var(--sv-ink)",
  PROCESSING: "var(--chart-3)",
  SHIPPED: "var(--chart-4)",
  DELIVERED: "#5b7a12",
  EXPIRED: "#8a4b08",
  FAILED: "var(--destructive)",
  CANCELLED: "#7f1d1d",
};

/** Month-to-date store window, matching the default Reports range in WIB. */
export function currentMonthReportRange(now: Date = new Date()): ReportDateRange {
  return defaultReportRange(now);
}

export function safeNonNegativeInt(value: unknown): number {
  if (typeof value !== "number" || !Number.isFinite(value) || value < 0) {
    return 0;
  }
  return Math.floor(value);
}

export function orderStatusChartRows(
  counts: Record<string, number> | null | undefined,
): OrderStatusChartRow[] {
  return ADMIN_ORDER_STATUSES.map((status) => ({
    status,
    label: orderStatusLabel(status),
    count: safeNonNegativeInt(counts?.[status]),
    fill: ORDER_STATUS_CHART_COLORS[status],
  }));
}

export function orderStatusPieRows(rows: OrderStatusChartRow[]): OrderStatusChartRow[] {
  return rows.filter((row) => row.count > 0);
}

export function dashboardOrderTotal(rows: OrderStatusChartRow[]): number {
  return rows.reduce((sum, row) => sum + row.count, 0);
}

export function lowStockChartRows(
  variants: LowStockVariant[] | null | undefined,
  limit = LOW_STOCK_CHART_LIMIT,
): LowStockVariant[] {
  if (!variants || limit <= 0) {
    return [];
  }

  return variants
    .filter((variant) => Number.isFinite(variant.stock) && variant.stock <= LOW_STOCK_THRESHOLD)
    .slice()
    .sort(
      (left, right) =>
        left.stock - right.stock ||
        left.product_name.localeCompare(right.product_name) ||
        left.size.localeCompare(right.size),
    )
    .slice(0, limit);
}

export function adminOrdersPagePath(filters: {
  status?: string | null;
  orderNumber?: string | null;
}): string {
  const parsed = parseAdminOrderFilters(filters);
  const params = new URLSearchParams();
  if (parsed.status) {
    params.set("status", parsed.status);
  }
  if (parsed.orderNumber) {
    params.set("order_number", parsed.orderNumber);
  }
  const query = params.toString();
  return query ? `/admin/orders?${query}` : "/admin/orders";
}
