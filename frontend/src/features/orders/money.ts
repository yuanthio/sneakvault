import { formatIDR } from "@/lib/format";

export type OrderMoneyFields = {
  items_subtotal?: number | null;
  shipping_fee?: number | null;
  total_amount: number;
};

export type OrderMoneyBreakdown = {
  itemsSubtotal: number;
  shippingFee: number;
  totalAmount: number;
};

export type FormattedOrderMoneyBreakdown = {
  itemsSubtotal: string;
  shippingFee: string;
  totalAmount: string;
};

function finiteAmount(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

/**
 * Reads the persisted order breakdown. The payable total always comes from
 * `total_amount`; this helper never rebuilds the charged amount from line items.
 */
export function orderMoneyBreakdown(order: OrderMoneyFields): OrderMoneyBreakdown {
  const totalAmount = finiteAmount(order.total_amount) ?? 0;
  const itemsSubtotal = finiteAmount(order.items_subtotal);
  const shippingFee = finiteAmount(order.shipping_fee);

  if (itemsSubtotal !== null && shippingFee !== null) {
    return { itemsSubtotal, shippingFee, totalAmount };
  }

  // Older payloads without shipping fields were charged as the product total only.
  return {
    itemsSubtotal: totalAmount,
    shippingFee: 0,
    totalAmount,
  };
}

export function formatOrderMoneyBreakdown(order: OrderMoneyFields): FormattedOrderMoneyBreakdown {
  const breakdown = orderMoneyBreakdown(order);
  return {
    itemsSubtotal: formatIDR(breakdown.itemsSubtotal),
    shippingFee: formatIDR(breakdown.shippingFee),
    totalAmount: formatIDR(breakdown.totalAmount),
  };
}

export function moneyBreakdownMatchesTotal(breakdown: OrderMoneyBreakdown): boolean {
  return breakdown.itemsSubtotal + breakdown.shippingFee === breakdown.totalAmount;
}
