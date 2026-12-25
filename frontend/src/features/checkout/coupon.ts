const COUPON_CODE_PATTERN = /^[A-Z0-9_-]{3,40}$/;

/** Trims and uppercases a coupon code the same way the backend matches codes. */
export function normalizeCouponCode(code: string | null | undefined): string {
  return (code ?? "").trim().toUpperCase();
}

export function isValidCouponCode(code: string): boolean {
  return COUPON_CODE_PATTERN.test(normalizeCouponCode(code));
}

/** True when the typed draft is not the code currently sent to quote/checkout. */
export function couponDraftNeedsApply(draft: string, applied: string): boolean {
  return normalizeCouponCode(draft) !== normalizeCouponCode(applied);
}

export function quoteMatchesAppliedCoupon(
  quote: { coupon_code?: string | null; discount_amount?: number | null },
  applied: string,
): boolean {
  const appliedCode = normalizeCouponCode(applied);
  const quotedCode = normalizeCouponCode(quote.coupon_code);
  if (appliedCode === "") {
    return quotedCode === "" && (quote.discount_amount ?? 0) === 0;
  }
  return quotedCode === appliedCode && (quote.discount_amount ?? 0) > 0;
}

export type CouponQuoteStatus = "idle" | "pending" | "applied" | "rejected";

/** Applied means the latest successful quote accepted this code. A typed code alone is not applied. */
export function couponQuoteStatus(input: {
  applied: string;
  hasAddress: boolean;
  isFetching: boolean;
  isError: boolean;
  quote?: { coupon_code?: string | null; discount_amount?: number | null } | null;
}): CouponQuoteStatus {
  const applied = normalizeCouponCode(input.applied);
  if (!applied) {
    return "idle";
  }
  if (!input.hasAddress || input.isFetching) {
    return "pending";
  }
  if (input.isError) {
    return "rejected";
  }
  if (!input.quote) {
    return "pending";
  }
  return quoteMatchesAppliedCoupon(input.quote, applied) ? "applied" : "rejected";
}
