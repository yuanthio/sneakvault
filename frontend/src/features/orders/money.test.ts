import { describe, expect, it } from "vitest";

import {
  formatDiscountLabel,
  formatOrderMoneyBreakdown,
  moneyBreakdownMatchesTotal,
  orderMoneyBreakdown,
} from "./money";

describe("orderMoneyBreakdown", () => {
  it("keeps the persisted subtotal, shipping fee, and charged total", () => {
    expect(
      orderMoneyBreakdown({
        items_subtotal: 1_299_000,
        shipping_fee: 20_000,
        total_amount: 1_319_000,
      }),
    ).toEqual({
      itemsSubtotal: 1_299_000,
      shippingFee: 20_000,
      discountAmount: 0,
      couponCode: "",
      totalAmount: 1_319_000,
    });
  });

  it("keeps an explicit zero shipping fee instead of treating it as missing", () => {
    expect(
      orderMoneyBreakdown({
        items_subtotal: 500_000,
        shipping_fee: 0,
        total_amount: 500_000,
      }),
    ).toEqual({
      itemsSubtotal: 500_000,
      shippingFee: 0,
      discountAmount: 0,
      couponCode: "",
      totalAmount: 500_000,
    });
  });

  it("keeps the persisted coupon discount without rebuilding the charged total", () => {
    const breakdown = orderMoneyBreakdown({
      items_subtotal: 1_399_000,
      shipping_fee: 10_000,
      discount_amount: 139_900,
      coupon_code: "live17a",
      total_amount: 1_269_100,
    });
    expect(breakdown).toEqual({
      itemsSubtotal: 1_399_000,
      shippingFee: 10_000,
      discountAmount: 139_900,
      couponCode: "LIVE17A",
      totalAmount: 1_269_100,
    });
    expect(moneyBreakdownMatchesTotal(breakdown)).toBe(true);
  });

  it("falls back to the charged total for historical orders without a shipping breakdown", () => {
    expect(orderMoneyBreakdown({ total_amount: 1_499_000 })).toEqual({
      itemsSubtotal: 1_499_000,
      shippingFee: 0,
      discountAmount: 0,
      couponCode: "",
      totalAmount: 1_499_000,
    });
  });

  it("does not rebuild the charged total from subtotal plus shipping", () => {
    const breakdown = orderMoneyBreakdown({
      items_subtotal: 100_000,
      shipping_fee: 20_000,
      total_amount: 999_000,
    });
    expect(breakdown.totalAmount).toBe(999_000);
    expect(moneyBreakdownMatchesTotal(breakdown)).toBe(false);
  });
});

describe("formatOrderMoneyBreakdown", () => {
  it("formats subtotal, shipping, discount, and total as rupiah", () => {
    const formatted = formatOrderMoneyBreakdown({
      items_subtotal: 1_299_000,
      shipping_fee: 15_000,
      discount_amount: 50_000,
      total_amount: 1_264_000,
    });
    expect(formatted.itemsSubtotal).toMatch(/1\.299\.000/);
    expect(formatted.shippingFee).toMatch(/15\.000/);
    expect(formatted.discountAmount).toMatch(/50\.000/);
    expect(formatted.totalAmount).toMatch(/1\.264\.000/);
    expect(formatted.totalAmount).toContain("Rp");
  });
});

describe("formatDiscountLabel", () => {
  it("shows the coupon code with the server discount amount", () => {
    expect(formatDiscountLabel(139_900, "live17a")).toMatch(/LIVE17A/);
    expect(formatDiscountLabel(139_900, "live17a")).toMatch(/139\.900/);
  });
});
