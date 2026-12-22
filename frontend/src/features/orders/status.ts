export const ORDER_STATUSES = [
  "PENDING",
  "PAID",
  "PROCESSING",
  "SHIPPED",
  "DELIVERED",
  "EXPIRED",
  "FAILED",
  "CANCELLED",
] as const;

export type OrderStatus = (typeof ORDER_STATUSES)[number];

export type OrderStatusBadgeVariant = "secondary" | "outline" | "destructive" | "default";

const ORDER_STATUS_LABELS: Record<OrderStatus, string> = {
  PENDING: "Pending payment",
  PAID: "Paid",
  PROCESSING: "Processing",
  SHIPPED: "Shipped",
  DELIVERED: "Delivered",
  EXPIRED: "Expired",
  FAILED: "Failed",
  CANCELLED: "Cancelled",
};

export function isOrderStatus(value: string): value is OrderStatus {
  return (ORDER_STATUSES as readonly string[]).includes(value);
}

export function orderStatusLabel(status: string): string {
  return isOrderStatus(status) ? ORDER_STATUS_LABELS[status] : status;
}

export function orderStatusBadgeVariant(status: string): OrderStatusBadgeVariant {
  switch (status) {
    case "PAID":
    case "DELIVERED":
      return "default";
    case "PENDING":
    case "PROCESSING":
    case "SHIPPED":
      return "secondary";
    case "FAILED":
    case "EXPIRED":
    case "CANCELLED":
      return "destructive";
    default:
      return "outline";
  }
}

export function canMemberCancelOrder(order: { status: string; can_cancel?: boolean }): boolean {
  // Require both the API flag and PENDING so a stale or tampered status cannot show cancel.
  return order.status === "PENDING" && order.can_cancel === true;
}

export function canMemberContinuePay(order: { status: string; can_continue_pay?: boolean }): boolean {
  return order.status === "PENDING" && order.can_continue_pay === true;
}

export function isFulfillmentStatus(status: string): boolean {
  return status === "PROCESSING" || status === "SHIPPED" || status === "DELIVERED";
}

export function nextFulfillmentStatus(
  status: string,
): "PROCESSING" | "SHIPPED" | "DELIVERED" | null {
  switch (status) {
    case "PAID":
      return "PROCESSING";
    case "PROCESSING":
      return "SHIPPED";
    case "SHIPPED":
      return "DELIVERED";
    default:
      return null;
  }
}

export function fulfillmentActionLabel(nextStatus: "PROCESSING" | "SHIPPED" | "DELIVERED"): string {
  switch (nextStatus) {
    case "PROCESSING":
      return "Mark as processing";
    case "SHIPPED":
      return "Mark as shipped";
    case "DELIVERED":
      return "Mark as delivered";
  }
}
