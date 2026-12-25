import { describe, expect, it } from "vitest";

import {
  couponDraftNeedsApply,
  couponQuoteStatus,
  isValidCouponCode,
  normalizeCouponCode,
  quoteMatchesAppliedCoupon,
} from "./coupon";

describe("normalizeCouponCode", () => {
  it("trims and uppercases codes", () => {
    expect(normalizeCouponCode("  save10 ")).toBe("SAVE10");
  });
});

describe("isValidCouponCode", () => {
  it("accepts the backend code alphabet", () => {
    expect(isValidCouponCode("SAVE-10")).toBe(true);
    expect(isValidCouponCode("ab")).toBe(false);
    expect(isValidCouponCode("save 10")).toBe(false);
  });
});

describe("couponDraftNeedsApply", () => {
  it("ignores casing and spaces when the applied code is unchanged", () => {
    expect(couponDraftNeedsApply(" save10 ", "SAVE10")).toBe(false);
  });

  it("requires apply when the draft differs from the quoted code", () => {
    expect(couponDraftNeedsApply("SAVE10", "")).toBe(true);
    expect(couponDraftNeedsApply("", "SAVE10")).toBe(true);
  });
});

describe("quoteMatchesAppliedCoupon", () => {
  it("accepts a server discount for the applied code", () => {
    expect(
      quoteMatchesAppliedCoupon({ coupon_code: "save10", discount_amount: 10_000 }, "SAVE10"),
    ).toBe(true);
  });

  it("rejects a quote that ignored the applied coupon", () => {
    expect(quoteMatchesAppliedCoupon({ discount_amount: 0 }, "SAVE10")).toBe(false);
  });

  it("requires a zero discount when no coupon is applied", () => {
    expect(quoteMatchesAppliedCoupon({ discount_amount: 0 }, "")).toBe(true);
    expect(
      quoteMatchesAppliedCoupon({ coupon_code: "SAVE10", discount_amount: 10_000 }, ""),
    ).toBe(false);
  });
});

describe("couponQuoteStatus", () => {
  it("stays pending until a successful quote accepts the code", () => {
    expect(
      couponQuoteStatus({
        applied: "SAVE10",
        hasAddress: false,
        isFetching: false,
        isError: false,
      }),
    ).toBe("pending");
    expect(
      couponQuoteStatus({
        applied: "SAVE10",
        hasAddress: true,
        isFetching: true,
        isError: false,
      }),
    ).toBe("pending");
  });

  it("marks the coupon applied only after the quote matches", () => {
    expect(
      couponQuoteStatus({
        applied: "SAVE10",
        hasAddress: true,
        isFetching: false,
        isError: false,
        quote: { coupon_code: "SAVE10", discount_amount: 10_000 },
      }),
    ).toBe("applied");
  });

  it("rejects a code when the quote fails or ignores the coupon", () => {
    expect(
      couponQuoteStatus({
        applied: "SAVE10",
        hasAddress: true,
        isFetching: false,
        isError: true,
      }),
    ).toBe("rejected");
    expect(
      couponQuoteStatus({
        applied: "SAVE10",
        hasAddress: true,
        isFetching: false,
        isError: false,
        quote: { discount_amount: 0 },
      }),
    ).toBe("rejected");
  });
});
