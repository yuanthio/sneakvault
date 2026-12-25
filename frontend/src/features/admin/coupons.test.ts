import { describe, expect, it } from "vitest";

import {
  couponToFormValues,
  couponToUpsertPayload,
  datetimeLocalToIso,
  formatCouponOffer,
  isoToDatetimeLocal,
  sortCoupons,
  toUpsertCouponPayload,
} from "./coupons";
import { couponSchema } from "./schemas";
import type { Coupon } from "./types";

const validForm = {
  code: "save10",
  discount_type: "PERCENT" as const,
  discount_value: "10",
  min_subtotal: "0",
  max_discount: "",
  usage_limit: "",
  per_user_limit: "1",
  starts_at: "2026-01-01T00:00:00",
  ends_at: "2026-12-31T23:59:59",
  is_active: true,
};

const sampleCoupon: Coupon = {
  id: "coupon-1",
  code: "SAVE10",
  discount_type: "PERCENT",
  discount_value: 10,
  min_subtotal: 0,
  max_discount: 50_000,
  usage_limit: 100,
  per_user_limit: 1,
  starts_at: "2026-01-01T00:00:00.000Z",
  ends_at: "2026-12-31T16:59:59.000Z",
  is_active: true,
  created_at: "2026-01-01T00:00:00.000Z",
  updated_at: "2026-01-01T00:00:00.000Z",
};

describe("couponSchema", () => {
  it("accepts a valid percent coupon and empty optional caps", () => {
    expect(couponSchema.parse(validForm).code).toBe("save10");
  });

  it("rejects a percent discount above 100", () => {
    const result = couponSchema.safeParse({ ...validForm, discount_value: "150" });
    expect(result.success).toBe(false);
  });

  it("rejects a zero maximum discount instead of treating it as unlimited", () => {
    const result = couponSchema.safeParse({ ...validForm, max_discount: "0" });
    expect(result.success).toBe(false);
  });

  it("rejects an end time that is not after the start time", () => {
    const result = couponSchema.safeParse({
      ...validForm,
      starts_at: "2026-12-31T23:59:59",
      ends_at: "2026-01-01T00:00:00",
    });
    expect(result.success).toBe(false);
  });

  it("rejects a short coupon code", () => {
    const result = couponSchema.safeParse({ ...validForm, code: "A" });
    expect(result.success).toBe(false);
  });
});

describe("coupon payload helpers", () => {
  it("uppercases the code and sends null for empty optional caps", () => {
    const payload = toUpsertCouponPayload(validForm);
    expect(payload.code).toBe("SAVE10");
    expect(payload.max_discount).toBeNull();
    expect(payload.usage_limit).toBeNull();
    expect(payload.starts_at).toMatch(/Z$/);
    expect(payload.is_active).toBe(true);
  });

  it("round-trips datetime-local through ISO in the local timezone, including seconds", () => {
    const iso = datetimeLocalToIso("2026-06-01T08:30:59");
    expect(iso).toBeTruthy();
    expect(isoToDatetimeLocal(iso ?? "")).toBe("2026-06-01T08:30:59");
  });

  it("keeps stored timestamps when an edit does not change the displayed window", () => {
    const form = couponToFormValues({
      ...sampleCoupon,
      starts_at: "2026-01-01T00:00:00.123Z",
      ends_at: "2026-12-31T23:59:59.456Z",
    });
    const payload = toUpsertCouponPayload(form, {
      starts_at: "2026-01-01T00:00:00.123Z",
      ends_at: "2026-12-31T23:59:59.456Z",
    });
    expect(payload.starts_at).toBe("2026-01-01T00:00:00.123Z");
    expect(payload.ends_at).toBe("2026-12-31T23:59:59.456Z");
  });

  it("keeps stored seconds when a datetime-local control omits them", () => {
    const original = {
      starts_at: "2026-01-01T00:00:00.000Z",
      ends_at: "2026-12-31T23:59:59.000Z",
    };
    const form = {
      ...couponToFormValues({ ...sampleCoupon, ...original }),
      starts_at: isoToDatetimeLocal(original.starts_at).slice(0, 16),
      ends_at: isoToDatetimeLocal(original.ends_at).slice(0, 16),
    };
    const payload = toUpsertCouponPayload(form, original);
    expect(payload.starts_at).toBe(original.starts_at);
    expect(payload.ends_at).toBe(original.ends_at);
  });

  it("keeps stored timestamps when toggling active status", () => {
    expect(couponToUpsertPayload(sampleCoupon, false)).toMatchObject({
      code: "SAVE10",
      starts_at: sampleCoupon.starts_at,
      ends_at: sampleCoupon.ends_at,
      is_active: false,
    });
  });

  it("maps a stored coupon back into form fields", () => {
    const form = couponToFormValues(sampleCoupon);
    expect(form.code).toBe("SAVE10");
    expect(form.max_discount).toBe("50000");
    expect(form.starts_at).toBe(isoToDatetimeLocal(sampleCoupon.starts_at));
  });
});

describe("formatCouponOffer", () => {
  it("describes percent and fixed offers without inventing a checkout total", () => {
    expect(formatCouponOffer(sampleCoupon)).toMatch(/10% off/);
    expect(formatCouponOffer(sampleCoupon)).toMatch(/50\.000/);
    expect(
      formatCouponOffer({ discount_type: "FIXED", discount_value: 25_000, max_discount: null }),
    ).toMatch(/25\.000/);
  });
});

describe("sortCoupons", () => {
  it("lists active coupons first, then by code", () => {
    const inactive = { ...sampleCoupon, id: "coupon-2", code: "AAA", is_active: false };
    const later = { ...sampleCoupon, id: "coupon-3", code: "ZZZ" };
    expect(sortCoupons([later, inactive, sampleCoupon]).map((coupon) => coupon.code)).toEqual([
      "SAVE10",
      "ZZZ",
      "AAA",
    ]);
  });
});
