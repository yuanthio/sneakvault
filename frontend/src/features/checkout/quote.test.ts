import { describe, expect, it } from "vitest";

import {
  checkoutItemsPayload,
  checkoutMoneyMatches,
  checkoutQuoteFingerprint,
  checkoutRequestPayload,
  isCheckoutQuoteReady,
} from "./quote";

const address = {
  id: "addr-a",
  city: "Jakarta",
  updated_at: "2026-12-25T00:00:00Z",
};

describe("checkoutItemsPayload", () => {
  it("sends only variant ids and quantities", () => {
    expect(
      checkoutItemsPayload([
        {
          product_variant_id: "44444444-4444-4444-4444-444444444407",
          quantity: 2,
        },
      ]),
    ).toEqual([
      {
        product_variant_id: "44444444-4444-4444-4444-444444444407",
        quantity: 2,
      },
    ]);
  });
});

describe("checkoutRequestPayload", () => {
  it("sends address, size lines, and a normalized coupon without prices", () => {
    expect(
      checkoutRequestPayload(
        "addr-a",
        [{ product_variant_id: "v1", quantity: 1 }],
        " save10 ",
      ),
    ).toEqual({
      address_id: "addr-a",
      items: [{ product_variant_id: "v1", quantity: 1 }],
      coupon_code: "SAVE10",
    });
  });

  it("omits an empty coupon code", () => {
    expect(
      checkoutRequestPayload("addr-a", [{ product_variant_id: "v1", quantity: 1 }], "  "),
    ).toEqual({
      address_id: "addr-a",
      items: [{ product_variant_id: "v1", quantity: 1 }],
    });
  });
});

describe("checkoutQuoteFingerprint", () => {
  it("changes when the address, city, address version, quantity, or coupon changes", () => {
    const items = [{ product_variant_id: "v1", quantity: 1 }];
    expect(checkoutQuoteFingerprint(address, items)).not.toBe(
      checkoutQuoteFingerprint({ ...address, id: "addr-b" }, items),
    );
    expect(checkoutQuoteFingerprint(address, items)).not.toBe(
      checkoutQuoteFingerprint({ ...address, city: "Bandung" }, items),
    );
    expect(checkoutQuoteFingerprint(address, items)).not.toBe(
      checkoutQuoteFingerprint({ ...address, updated_at: "2026-12-25T01:00:00Z" }, items),
    );
    expect(checkoutQuoteFingerprint(address, items)).not.toBe(
      checkoutQuoteFingerprint(address, [{ product_variant_id: "v1", quantity: 2 }]),
    );
    expect(checkoutQuoteFingerprint(address, items, "SAVE10")).not.toBe(
      checkoutQuoteFingerprint(address, items, ""),
    );
  });

  it("is stable across item order, city casing, and coupon casing", () => {
    expect(
      checkoutQuoteFingerprint(
        address,
        [
          { product_variant_id: "v2", quantity: 1 },
          { product_variant_id: "v1", quantity: 3 },
        ],
        "save10",
      ),
    ).toBe(
      checkoutQuoteFingerprint(
        { ...address, city: "jakarta" },
        [
          { product_variant_id: "v1", quantity: 3 },
          { product_variant_id: "v2", quantity: 1 },
        ],
        "SAVE10",
      ),
    );
  });
});

describe("checkoutMoneyMatches", () => {
  const quote = {
    items_subtotal: 1_199_000,
    shipping_fee: 15_000,
    discount_amount: 0,
    total_amount: 1_214_000,
    city: "Jakarta",
  };

  it("accepts the same charged breakdown", () => {
    expect(checkoutMoneyMatches(quote, { ...quote, city: "jakarta" })).toBe(true);
  });

  it("rejects a changed shipping fee, city, or coupon discount", () => {
    expect(checkoutMoneyMatches(quote, { ...quote, shipping_fee: 20_000, total_amount: 1_219_000 })).toBe(
      false,
    );
    expect(checkoutMoneyMatches(quote, { ...quote, city: "Bandung" })).toBe(false);
    expect(
      checkoutMoneyMatches(quote, {
        ...quote,
        discount_amount: 50_000,
        coupon_code: "SAVE10",
        total_amount: 1_164_000,
      }),
    ).toBe(false);
  });

  it("compares checkout totals even when the charged payload omits city", () => {
    expect(
      checkoutMoneyMatches(quote, {
        items_subtotal: 1_199_000,
        shipping_fee: 15_000,
        discount_amount: 0,
        total_amount: 1_214_000,
      }),
    ).toBe(true);
  });
});

describe("isCheckoutQuoteReady", () => {
  it("requires a settled successful quote", () => {
    expect(isCheckoutQuoteReady({ hasQuote: true, isError: false, isFetching: false })).toBe(true);
    expect(isCheckoutQuoteReady({ hasQuote: true, isError: false, isFetching: true })).toBe(false);
    expect(isCheckoutQuoteReady({ hasQuote: true, isError: true, isFetching: false })).toBe(false);
    expect(isCheckoutQuoteReady({ hasQuote: false, isError: false, isFetching: false })).toBe(false);
  });
});
