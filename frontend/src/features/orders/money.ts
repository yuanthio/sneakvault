import { formatIDR } from "@/lib/format";

export type OrderMoneyFields = {
  items_subtotal?: number | null;
  shipping_fee?: number | null;
  discount_amount?: number | null;
  coupon_code?: string | null;
  total_amount: number;
};

export type OrderMoneyBreakdown = {
  itemsSubtotal: number;
  shippingFee: number;
  discountAmount: number;
  couponCode: string;
  totalAmount: number;
};

export type FormattedOrderMoneyBreakdown = {
  itemsSubtotal: string;
  shippingFee: string;
  discountAmount: string;
  totalAmount: string;
};

function finiteAmount(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function couponCode(value: unknown): string {
  return typeof value === "string" ? value.trim().toUpperCase() : "";
}

/**
 * Reads the persisted order breakdown. The payable total always comes from
 * `total_amount`; this helper never rebuilds the charged amount from line items.
 */
export function orderMoneyBreakdown(order: OrderMoneyFields): OrderMoneyBreakdown {
  const totalAmount = finiteAmount(order.total_amount) ?? 0;
  const itemsSubtotal = finiteAmount(order.items_subtotal);
  const shippingFee = finiteAmount(order.shipping_fee);
  const discountAmount = finiteAmount(order.discount_amount) ?? 0;
  const code = couponCode(order.coupon_code);

  if (itemsSubtotal !== null && shippingFee !== null) {
    return { itemsSubtotal, shippingFee, discountAmount, couponCode: code, totalAmount };
  }

  // Older payloads without shipping fields were charged as the product total only.
  return {
    itemsSubtotal: totalAmount,
    shippingFee: 0,
    discountAmount: 0,
    couponCode: "",
    totalAmount,
  };
}

export function formatOrderMoneyBreakdown(order: OrderMoneyFields): FormattedOrderMoneyBreakdown {
  const breakdown = orderMoneyBreakdown(order);
  return {
    itemsSubtotal: formatIDR(breakdown.itemsSubtotal),
    shippingFee: formatIDR(breakdown.shippingFee),
    discountAmount: formatIDR(breakdown.discountAmount),
    totalAmount: formatIDR(breakdown.totalAmount),
  };
}

export function moneyBreakdownMatchesTotal(breakdown: OrderMoneyBreakdown): boolean {
  return breakdown.itemsSubtotal - breakdown.discountAmount + breakdown.shippingFee === breakdown.totalAmount;
}

export function formatDiscountLabel(discountAmount: number, couponCodeValue?: string | null): string {
  const amount = formatIDR(Number.isFinite(discountAmount) ? discountAmount : 0);
  const code = couponCode(couponCodeValue);
  return code ? `${code} · −${amount}` : `−${amount}`;
}
