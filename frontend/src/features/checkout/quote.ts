import type { CheckoutItemRequest } from "./types";

export type CheckoutQuoteAddress = {
  id: string;
  city: string;
  updated_at?: string;
};

export type CheckoutMoneySnapshot = {
  items_subtotal: number;
  shipping_fee: number;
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

function normalizeCity(city: string | undefined): string {
  return (city ?? "").trim().toLowerCase();
}

export function checkoutQuoteFingerprint(
  address: CheckoutQuoteAddress,
  items: Array<{ product_variant_id: string; quantity: number }>,
): string {
  const lines = [...items]
    .map((item) => `${item.product_variant_id}:${item.quantity}`)
    .sort()
    .join("|");
  // City and updated_at belong in the key so editing the same address invalidates a stale quote.
  return `${address.id}:${normalizeCity(address.city)}:${address.updated_at ?? ""}:${lines}`;
}

export function checkoutMoneyMatches(
  left: CheckoutMoneySnapshot,
  right: CheckoutMoneySnapshot,
): boolean {
  if (
    left.items_subtotal !== right.items_subtotal ||
    left.shipping_fee !== right.shipping_fee ||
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
