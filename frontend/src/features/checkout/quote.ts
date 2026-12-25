import { normalizeCouponCode } from "./coupon";
import type { CheckoutItemRequest, CheckoutRequest } from "./types";

export type CheckoutQuoteAddress = {
  id: string;
  city: string;
  updated_at?: string;
};

export type CheckoutMoneySnapshot = {
  items_subtotal: number;
  shipping_fee: number;
  discount_amount?: number | null;
  coupon_code?: string | null;
  total_amount: number;
  city?: string;
};

/** Builds the quote/checkout item payload. Prices and shipping stay off the client request. */
export function checkoutItemsPayload(
  items: Array<{ product_variant_id: string; quantity: number }>,
): CheckoutItemRequest[] {
  return items.map((item) => ({
    product_variant_id: item.product_variant_id,
    quantity: item.quantity,
  }));
}

/**
 * Builds the checkout/quote body. Discount and totals are never sent;
 * the backend prices the cart and optional coupon again.
 */
export function checkoutRequestPayload(
  addressId: string,
  items: Array<{ product_variant_id: string; quantity: number }>,
  couponCode?: string | null,
): CheckoutRequest {
  const payload: CheckoutRequest = {
    address_id: addressId,
    items: checkoutItemsPayload(items),
  };
  const code = normalizeCouponCode(couponCode);
  if (code) {
    payload.coupon_code = code;
  }
  return payload;
}

function normalizeCity(city: string | undefined): string {
  return (city ?? "").trim().toLowerCase();
}

function moneyAmount(value: number | null | undefined): number {
  return typeof value === "number" && Number.isFinite(value) ? value : 0;
}

export function checkoutQuoteFingerprint(
  address: CheckoutQuoteAddress,
  items: Array<{ product_variant_id: string; quantity: number }>,
  couponCode = "",
): string {
  const lines = [...items]
    .map((item) => `${item.product_variant_id}:${item.quantity}`)
    .sort()
    .join("|");
  // City, updated_at, and coupon belong in the key so a stale quote cannot be reused.
  return `${address.id}:${normalizeCity(address.city)}:${address.updated_at ?? ""}:${lines}:${normalizeCouponCode(couponCode)}`;
}

export function checkoutMoneyMatches(
  left: CheckoutMoneySnapshot,
  right: CheckoutMoneySnapshot,
): boolean {
  if (
    left.items_subtotal !== right.items_subtotal ||
    left.shipping_fee !== right.shipping_fee ||
    moneyAmount(left.discount_amount) !== moneyAmount(right.discount_amount) ||
    normalizeCouponCode(left.coupon_code) !== normalizeCouponCode(right.coupon_code) ||
    left.total_amount !== right.total_amount
  ) {
    return false;
  }
  // Checkout responses omit city; compare destination only when both sides include it.
  if (left.city === undefined || right.city === undefined) {
    return true;
  }
  return normalizeCity(left.city) === normalizeCity(right.city);
}

export function isCheckoutQuoteReady(input: {
  hasQuote: boolean;
  isError: boolean;
  isFetching: boolean;
}): boolean {
  return input.hasQuote && !input.isError && !input.isFetching;
}
