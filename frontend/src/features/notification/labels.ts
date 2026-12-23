export const NOTIFICATION_TYPES = [
  "ORDER_PAID",
  "ORDER_CANCELLED",
  "ORDER_EXPIRED",
  "ORDER_FAILED",
  "ORDER_PROCESSING",
  "ORDER_SHIPPED",
  "ORDER_DELIVERED",
] as const;

export type NotificationType = (typeof NOTIFICATION_TYPES)[number];

export type NotificationBadgeVariant = "secondary" | "outline" | "destructive" | "default";

const NOTIFICATION_TYPE_LABELS: Record<NotificationType, string> = {
  ORDER_PAID: "Paid",
  ORDER_CANCELLED: "Cancelled",
  ORDER_EXPIRED: "Expired",
  ORDER_FAILED: "Failed",
  ORDER_PROCESSING: "Processing",
  ORDER_SHIPPED: "Shipped",
  ORDER_DELIVERED: "Delivered",
};

export function isNotificationType(value: string): value is NotificationType {
  return (NOTIFICATION_TYPES as readonly string[]).includes(value);
}

export function notificationTypeLabel(type: string): string {
  return isNotificationType(type) ? NOTIFICATION_TYPE_LABELS[type] : "Update";
}

export function notificationTypeBadgeVariant(type: string): NotificationBadgeVariant {
  switch (type) {
    case "ORDER_PAID":
    case "ORDER_DELIVERED":
      return "default";
    case "ORDER_PROCESSING":
    case "ORDER_SHIPPED":
      return "secondary";
    case "ORDER_FAILED":
    case "ORDER_EXPIRED":
    case "ORDER_CANCELLED":
      return "destructive";
    default:
      return "outline";
  }
}

export function unreadBadgeLabel(count: number): string | null {
  if (!Number.isFinite(count) || count <= 0) {
    return null;
  }
  const whole = Math.floor(count);
  if (whole <= 0) {
    return null;
  }
  return whole > 99 ? "99+" : String(whole);
}

export function notificationBellLabel(count: number): string {
  const badge = unreadBadgeLabel(count);
  if (!badge) {
    return "Notifications";
  }
  return `Notifications, ${badge} unread`;
}

export function knownUnreadCount(count: number | undefined): number | null {
  if (typeof count !== "number" || !Number.isFinite(count) || count < 0) {
    return null;
  }
  return Math.floor(count);
}

export function listHasUnread(items: Array<{ is_read: boolean }>): boolean {
  return items.some((item) => !item.is_read);
}

export function canMarkAllNotificationsRead(
  unreadCount: number | null,
  items: Array<{ is_read: boolean }>,
): boolean {
  if (listHasUnread(items)) {
    return true;
  }
  if (unreadCount === null) {
    return true;
  }
  return unreadCount > 0;
}

export function unreadSummaryLabel(unreadCount: number | null, items: Array<{ is_read: boolean }>): string {
  if (unreadCount !== null) {
    return unreadCount > 0 ? `${unreadCount} unread` : "All caught up";
  }
  if (listHasUnread(items)) {
    return "Unread notifications";
  }
  return "Unread count unavailable";
}

export function notificationOrderHref(orderNumber?: string | null): string | null {
  const normalized = orderNumber?.trim();
  if (!normalized) {
    return null;
  }
  return `/account/orders/${encodeURIComponent(normalized)}`;
}

export function formatNotificationTime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  return date.toLocaleString("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}
