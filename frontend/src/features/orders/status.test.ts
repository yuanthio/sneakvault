import { describe, expect, it } from "vitest";

import {
  canMemberCancelOrder,
  canMemberContinuePay,
  closedUnpaidOrderNotice,
  fulfillmentActionLabel,
  isClosedUnpaidStatus,
  isOrderEmailStatus,
  isPendingPaymentRefresh,
  memberOrderEmailNotice,
  memberOrderActions,
  nextFulfillmentStatus,
  orderStatusBadgeVariant,
  orderStatusLabel,
  paymentStatusSyncMessage,
} from "./status";

describe("orderStatusLabel", () => {
  it("labels payment and fulfillment statuses", () => {
    expect(orderStatusLabel("PENDING")).toBe("Pending payment");
    expect(orderStatusLabel("PROCESSING")).toBe("Processing");
    expect(orderStatusLabel("SHIPPED")).toBe("Shipped");
    expect(orderStatusLabel("DELIVERED")).toBe("Delivered");
  });

  it("falls back to the raw value for unknown statuses", () => {
    expect(orderStatusLabel("UNKNOWN")).toBe("UNKNOWN");
  });
});

describe("orderStatusBadgeVariant", () => {
  it("covers fulfillment statuses", () => {
    expect(orderStatusBadgeVariant("PROCESSING")).toBe("secondary");
    expect(orderStatusBadgeVariant("SHIPPED")).toBe("secondary");
    expect(orderStatusBadgeVariant("DELIVERED")).toBe("default");
  });
});

describe("member order actions", () => {
  it("allows cancel and continue pay only for pending orders flagged by the API", () => {
    expect(canMemberCancelOrder({ status: "PENDING", can_cancel: true })).toBe(true);
    expect(canMemberContinuePay({ status: "PENDING", can_continue_pay: true })).toBe(true);
  });

  it("hides cancel for paid orders even if a flag is forged", () => {
    expect(canMemberCancelOrder({ status: "PAID", can_cancel: true })).toBe(false);
    expect(canMemberContinuePay({ status: "PAID", can_continue_pay: true })).toBe(false);
  });

  it("hides cancel when the API does not allow it", () => {
    expect(canMemberCancelOrder({ status: "PENDING", can_cancel: false })).toBe(false);
  });
});

describe("reconciled pending order display", () => {
  it("keeps pay and cancel only while the reconciled order is still pending", () => {
    expect(
      memberOrderActions({ status: "PENDING", can_cancel: true, can_continue_pay: true }),
    ).toEqual({
      canContinuePay: true,
      canCancel: true,
      showClosedUnpaidNotice: false,
    });
  });

  it("hides pay and cancel after reconciliation marks the order paid", () => {
    expect(
      memberOrderActions({ status: "PAID", can_cancel: true, can_continue_pay: true }),
    ).toEqual({
      canContinuePay: false,
      canCancel: false,
      showClosedUnpaidNotice: false,
    });
    expect(paymentStatusSyncMessage("PAID")).toBe("Payment received.");
  });

  it("shows the closed status and blocks repayment for expired, failed, or cancelled orders", () => {
    for (const status of ["EXPIRED", "FAILED", "CANCELLED"] as const) {
      expect(isClosedUnpaidStatus(status)).toBe(true);
      expect(memberOrderActions({ status, can_cancel: true, can_continue_pay: true })).toEqual({
        canContinuePay: false,
        canCancel: false,
        showClosedUnpaidNotice: true,
      });
      expect(closedUnpaidOrderNotice(status)).toMatch(/cannot be retried on the same order/);
      expect(orderStatusLabel(status)).not.toBe("Pending payment");
    }
  });

  it("hides pay and cancel while a cached pending order is still being refreshed", () => {
    expect(isPendingPaymentRefresh("PENDING", true)).toBe(true);
    expect(isPendingPaymentRefresh("PENDING", false)).toBe(false);
    expect(isPendingPaymentRefresh("PAID", true)).toBe(false);
    expect(
      memberOrderActions(
        { status: "PENDING", can_cancel: true, can_continue_pay: true },
        { isFetching: true },
      ),
    ).toEqual({
      canContinuePay: false,
      canCancel: false,
      showClosedUnpaidNotice: false,
    });
    expect(
      memberOrderActions(
        { status: "PENDING", can_cancel: true, can_continue_pay: true },
        { isFetching: false },
      ),
    ).toEqual({
      canContinuePay: true,
      canCancel: true,
      showClosedUnpaidNotice: false,
    });
  });
});

describe("memberOrderEmailNotice", () => {
  it("explains account email confirmations without claiming inbox delivery", () => {
    expect(memberOrderEmailNotice("PENDING")).toMatch(/account email/);
    expect(memberOrderEmailNotice("PAID", "sent")).toMatch(/was sent to your account email/);
    expect(memberOrderEmailNotice("SHIPPED", "sent")).toMatch(/tracking number/);
    expect(memberOrderEmailNotice("DELIVERED", "pending")).toMatch(/waiting to be sent/);
    expect(memberOrderEmailNotice("CANCELLED", "unconfirmed")).toMatch(/may already have been sent/);
    expect(memberOrderEmailNotice("EXPIRED", "none")).toMatch(/was not recorded/);
    expect(memberOrderEmailNotice("FAILED", "none")).toMatch(/was not recorded/);
  });

  it("does not claim a confirmation was sent when the send state is missing or unfinished", () => {
    expect(memberOrderEmailNotice("PAID")).not.toMatch(/was sent|has been sent|already sent/i);
    expect(memberOrderEmailNotice("PAID", "pending")).not.toMatch(/was sent|has been sent/i);
    expect(memberOrderEmailNotice("SHIPPED", "none")).not.toMatch(/was sent|has been sent/i);
    expect(memberOrderEmailNotice("DELIVERED", "unconfirmed")).not.toMatch(/delivered to your inbox/i);
  });

  it("keeps processing on in-app notifications and ignores unknown statuses", () => {
    expect(isOrderEmailStatus("PROCESSING")).toBe(false);
    expect(memberOrderEmailNotice("PROCESSING", "sent")).toMatch(/stay in notifications/);
    expect(memberOrderEmailNotice("PROCESSING", "sent")).toMatch(/payment confirmation was sent/);
    expect(memberOrderEmailNotice("PROCESSING", "none")).toMatch(/was not recorded/);
    expect(memberOrderEmailNotice("PROCESSING")).not.toMatch(/tracking number/);
    expect(memberOrderEmailNotice("UNKNOWN", "sent")).toBeNull();
  });
});

describe("nextFulfillmentStatus", () => {
  it("advances paid orders sequentially", () => {
    expect(nextFulfillmentStatus("PAID")).toBe("PROCESSING");
    expect(nextFulfillmentStatus("PROCESSING")).toBe("SHIPPED");
    expect(nextFulfillmentStatus("SHIPPED")).toBe("DELIVERED");
    expect(fulfillmentActionLabel("SHIPPED")).toBe("Mark as shipped");
  });

  it("does not start fulfillment before payment or after delivery", () => {
    expect(nextFulfillmentStatus("PENDING")).toBeNull();
    expect(nextFulfillmentStatus("DELIVERED")).toBeNull();
    expect(nextFulfillmentStatus("CANCELLED")).toBeNull();
  });
});
