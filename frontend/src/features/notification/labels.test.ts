import { describe, expect, it } from "vitest";

import {
  canMarkAllNotificationsRead,
  knownUnreadCount,
  notificationBellLabel,
  notificationOrderHref,
  notificationTypeBadgeVariant,
  notificationTypeLabel,
  unreadBadgeLabel,
  unreadSummaryLabel,
} from "./labels";

describe("notificationTypeLabel", () => {
  it("labels each order status notification", () => {
    expect(notificationTypeLabel("ORDER_PAID")).toBe("Paid");
    expect(notificationTypeLabel("ORDER_CANCELLED")).toBe("Cancelled");
    expect(notificationTypeLabel("ORDER_EXPIRED")).toBe("Expired");
    expect(notificationTypeLabel("ORDER_FAILED")).toBe("Failed");
    expect(notificationTypeLabel("ORDER_PROCESSING")).toBe("Processing");
    expect(notificationTypeLabel("ORDER_SHIPPED")).toBe("Shipped");
    expect(notificationTypeLabel("ORDER_DELIVERED")).toBe("Delivered");
  });

  it("falls back for unknown types", () => {
    expect(notificationTypeLabel("SOMETHING")).toBe("Update");
    expect(notificationTypeBadgeVariant("SOMETHING")).toBe("outline");
  });

  it("maps status tones", () => {
    expect(notificationTypeBadgeVariant("ORDER_PAID")).toBe("default");
    expect(notificationTypeBadgeVariant("ORDER_SHIPPED")).toBe("secondary");
    expect(notificationTypeBadgeVariant("ORDER_FAILED")).toBe("destructive");
  });
});

describe("unreadBadgeLabel", () => {
  it("hides the badge when nothing is unread", () => {
    expect(unreadBadgeLabel(0)).toBeNull();
    expect(unreadBadgeLabel(-2)).toBeNull();
    expect(unreadBadgeLabel(Number.NaN)).toBeNull();
  });

  it("shows the unread count and caps large counts", () => {
    expect(unreadBadgeLabel(1)).toBe("1");
    expect(unreadBadgeLabel(99)).toBe("99");
    expect(unreadBadgeLabel(100)).toBe("99+");
  });

  it("describes the bell for assistive technology", () => {
    expect(notificationBellLabel(0)).toBe("Notifications");
    expect(notificationBellLabel(3)).toBe("Notifications, 3 unread");
  });
});

describe("notificationOrderHref", () => {
  it("links to the related order detail", () => {
    expect(notificationOrderHref("SV-1")).toBe("/account/orders/SV-1");
    expect(notificationOrderHref(" SV/2 ")).toBe("/account/orders/SV%2F2");
  });

  it("returns null when there is no order number", () => {
    expect(notificationOrderHref(undefined)).toBeNull();
    expect(notificationOrderHref("  ")).toBeNull();
  });
});

describe("unread recovery helpers", () => {
  it("treats a missing unread count as unknown", () => {
    expect(knownUnreadCount(undefined)).toBeNull();
    expect(knownUnreadCount(2)).toBe(2);
  });

  it("keeps mark all available when unread count is unknown or the list still has unread items", () => {
    expect(canMarkAllNotificationsRead(null, [])).toBe(true);
    expect(canMarkAllNotificationsRead(0, [{ is_read: false }])).toBe(true);
    expect(canMarkAllNotificationsRead(0, [{ is_read: true }])).toBe(false);
    expect(canMarkAllNotificationsRead(3, [])).toBe(true);
  });

  it("does not claim the inbox is caught up when unread count is unknown", () => {
    expect(unreadSummaryLabel(null, [])).toBe("Unread count unavailable");
    expect(unreadSummaryLabel(null, [{ is_read: false }])).toBe("Unread notifications");
    expect(unreadSummaryLabel(0, [])).toBe("All caught up");
  });
});
