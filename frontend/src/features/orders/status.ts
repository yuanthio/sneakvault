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

export function isClosedUnpaidStatus(status: string): boolean {
  return status === "EXPIRED" || status === "FAILED" || status === "CANCELLED";
}

const ORDER_EMAIL_STATUSES = [
  "PAID",
  "CANCELLED",
  "EXPIRED",
  "FAILED",
  "SHIPPED",
  "DELIVERED",
] as const;

export function isOrderEmailStatus(status: string): boolean {
  return (ORDER_EMAIL_STATUSES as readonly string[]).includes(status);
}

const ORDER_EMAIL_CONFIRMATION_STATES = ["none", "pending", "sent", "unconfirmed"] as const;

export type OrderEmailConfirmationState = (typeof ORDER_EMAIL_CONFIRMATION_STATES)[number];

export function isOrderEmailConfirmationState(value: string): value is OrderEmailConfirmationState {
  return (ORDER_EMAIL_CONFIRMATION_STATES as readonly string[]).includes(value);
}

function confirmationState(value: string | undefined): OrderEmailConfirmationState | null {
  if (!value || !isOrderEmailConfirmationState(value)) {
    return null;
  }
  return value;
}

// Account email is a side channel. Copy follows the recorded send state and never claims inbox delivery.
export function memberOrderEmailNotice(
  status: string,
  confirmationStateValue?: string,
): string | null {
  const state = confirmationState(confirmationStateValue);
  if (status === "PENDING") {
    return "If this order is paid, cancelled, expired, or the payment fails, a confirmation is also sent to your account email. This page stays the order record if a message does not arrive.";
  }
  if (status === "PROCESSING") {
    if (state === "sent") {
      return "Processing updates stay in notifications. The payment confirmation was sent to your account email.";
    }
    if (state === "pending") {
      return "Processing updates stay in notifications. The payment confirmation is waiting to be sent to your account email.";
    }
    if (state === "unconfirmed") {
      return "Processing updates stay in notifications. The payment confirmation may already have been sent to your account email. This page stays the order record.";
    }
    if (state === "none") {
      return "Processing updates stay in notifications. An account email confirmation was not recorded for this order.";
    }
    return "Processing updates stay in notifications. Account email confirmations are recorded with order status changes. This page stays the order record.";
  }
  if (status === "SHIPPED") {
    if (state === "sent") {
      return "The shipping confirmation, including the tracking number, was sent to your account email.";
    }
    if (state === "pending") {
      return "The shipping confirmation, including the tracking number, is waiting to be sent to your account email.";
    }
    if (state === "unconfirmed") {
      return "The shipping confirmation, including the tracking number, may already have been sent to your account email. This page stays the order record.";
    }
    if (state === "none") {
      return "An account email confirmation was not recorded for this shipment. This page and notifications stay the order record.";
    }
    return "Shipping confirmations, including the tracking number, are also sent to your account email when that confirmation is recorded. This page stays the order record.";
  }
  if (isOrderEmailStatus(status)) {
    if (state === "sent") {
      return "A confirmation for this order status was sent to your account email.";
    }
    if (state === "pending") {
      return "A confirmation for this order status is waiting to be sent to your account email.";
    }
    if (state === "unconfirmed") {
      return "A confirmation for this order status may already have been sent to your account email. This page stays the order record.";
    }
    if (state === "none") {
      return "An account email confirmation was not recorded for this order status. This page and notifications stay the order record.";
    }
    return "Account email confirmations are recorded with order status changes. This page stays the order record.";
  }
  return null;
}

export function closedUnpaidOrderNotice(status: string): string | null {
  switch (status) {
    case "EXPIRED":
      return "This order expired. Payment cannot be retried on the same order.";
    case "FAILED":
      return "This payment failed. Payment cannot be retried on the same order.";
    case "CANCELLED":
      return "This order was cancelled. Payment cannot be retried on the same order.";
    default:
      return null;
  }
}

export type MemberOrderActions = {
  canContinuePay: boolean;
  canCancel: boolean;
  showClosedUnpaidNotice: boolean;
};

export function isPendingPaymentRefresh(status: string, isFetching: boolean): boolean {
  // Cached PENDING data can be stale until GET reconciliation finishes.
  return status === "PENDING" && isFetching;
}

// Display flags follow the latest API status after backend reconciliation.
export function memberOrderActions(
  order: {
    status: string;
    can_cancel?: boolean;
    can_continue_pay?: boolean;
  },
  options?: { isFetching?: boolean },
): MemberOrderActions {
  const waitingForLatestStatus = isPendingPaymentRefresh(order.status, options?.isFetching === true);
  return {
    canContinuePay: !waitingForLatestStatus && canMemberContinuePay(order),
    canCancel: !waitingForLatestStatus && canMemberCancelOrder(order),
    showClosedUnpaidNotice: isClosedUnpaidStatus(order.status),
  };
}

export function paymentStatusSyncMessage(status: string): string {
  if (status === "PAID" || isFulfillmentStatus(status)) {
    return "Payment received.";
  }
  if (isClosedUnpaidStatus(status)) {
    return closedUnpaidOrderNotice(status) ?? "This order can no longer be paid.";
  }
  return "Checking the latest payment status.";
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
