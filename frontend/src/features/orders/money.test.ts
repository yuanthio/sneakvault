import { describe, expect, it } from "vitest";

import {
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
      totalAmount: 500_000,
    });
  });

  it("falls back to the charged total for historical orders without a shipping breakdown", () => {
    expect(orderMoneyBreakdown({ total_amount: 1_499_000 })).toEqual({
      itemsSubtotal: 1_499_000,
      shippingFee: 0,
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
  it("formats subtotal, shipping, and total as rupiah", () => {
    const formatted = formatOrderMoneyBreakdown({
      items_subtotal: 1_299_000,
      shipping_fee: 15_000,
      total_amount: 1_314_000,
    });
    expect(formatted.itemsSubtotal).toMatch(/1\.299\.000/);
    expect(formatted.shippingFee).toMatch(/15\.000/);
    expect(formatted.totalAmount).toMatch(/1\.314\.000/);
    expect(formatted.totalAmount).toContain("Rp");
  });
});
