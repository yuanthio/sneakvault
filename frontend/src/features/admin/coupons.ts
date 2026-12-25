import { formatIDR } from "@/lib/format";

import { couponSchema, type CouponFormValues } from "./schemas";
import type { Coupon, UpsertCouponPayload } from "./types";

export type { CouponFormValues };

const DATETIME_LOCAL_PATTERN = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2})?$/;

function normalizeDatetimeLocal(value: string): string {
  const trimmed = value.trim();
  if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(trimmed)) {
    return `${trimmed}:00`;
  }
  return trimmed;
}

function keepsStoredInstant(formValue: string, originalIso: string): boolean {
  const displayed = isoToDatetimeLocal(originalIso);
  const trimmed = formValue.trim();
  if (normalizeDatetimeLocal(trimmed) === displayed) {
    return true;
  }
  // Some datetime-local controls omit seconds even when step=1.
  return trimmed === displayed.slice(0, 16);
}

export const emptyCouponForm: CouponFormValues = {
  code: "",
  discount_type: "PERCENT",
  discount_value: "",
  min_subtotal: "0",
  max_discount: "",
  usage_limit: "",
  per_user_limit: "1",
  starts_at: "",
  ends_at: "",
  is_active: true,
};

function pad(value: number): string {
  return String(value).padStart(2, "0");
}

/** Converts an ISO timestamp to a datetime-local value in the browser timezone, including seconds. */
export function isoToDatetimeLocal(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

/** Interprets datetime-local as local time and returns UTC RFC3339. */
export function datetimeLocalToIso(value: string): string | null {
  const trimmed = normalizeDatetimeLocal(value);
  if (!DATETIME_LOCAL_PATTERN.test(trimmed)) {
    return null;
  }
  const date = new Date(trimmed);
  if (Number.isNaN(date.getTime())) {
    return null;
  }
  return date.toISOString();
}

function optionalPositiveInt(value: string): number | null {
  const trimmed = value.trim();
  if (trimmed === "") {
    return null;
  }
  return Number(trimmed);
}

export function couponToFormValues(coupon: Coupon): CouponFormValues {
  return {
    code: coupon.code,
    discount_type: coupon.discount_type,
    discount_value: String(coupon.discount_value),
    min_subtotal: String(coupon.min_subtotal),
    max_discount: coupon.max_discount == null ? "" : String(coupon.max_discount),
    usage_limit: coupon.usage_limit == null ? "" : String(coupon.usage_limit),
    per_user_limit: String(coupon.per_user_limit),
    starts_at: isoToDatetimeLocal(coupon.starts_at),
    ends_at: isoToDatetimeLocal(coupon.ends_at),
    is_active: coupon.is_active,
  };
}

export function toUpsertCouponPayload(
  values: CouponFormValues,
  original?: Pick<Coupon, "starts_at" | "ends_at">,
): UpsertCouponPayload {
  const parsed = couponSchema.parse(values);
  const startsAt = datetimeLocalToIso(parsed.starts_at);
  const endsAt = datetimeLocalToIso(parsed.ends_at);
  if (!startsAt || !endsAt) {
    throw new Error("coupon validity window is invalid");
  }
  return {
    code: parsed.code.trim().toUpperCase(),
    discount_type: parsed.discount_type,
    discount_value: Number(parsed.discount_value),
    min_subtotal: Number(parsed.min_subtotal),
    max_discount: optionalPositiveInt(parsed.max_discount),
    usage_limit: optionalPositiveInt(parsed.usage_limit),
    per_user_limit: Number(parsed.per_user_limit),
    // Keep the stored instant when the admin did not change the displayed local time.
    starts_at:
      original && keepsStoredInstant(parsed.starts_at, original.starts_at)
        ? original.starts_at
        : startsAt,
    ends_at:
      original && keepsStoredInstant(parsed.ends_at, original.ends_at) ? original.ends_at : endsAt,
    is_active: parsed.is_active,
  };
}

export function couponToUpsertPayload(coupon: Coupon, isActive = coupon.is_active): UpsertCouponPayload {
  return {
    code: coupon.code,
    discount_type: coupon.discount_type,
    discount_value: coupon.discount_value,
    min_subtotal: coupon.min_subtotal,
    max_discount: coupon.max_discount,
    usage_limit: coupon.usage_limit,
    per_user_limit: coupon.per_user_limit,
    starts_at: coupon.starts_at,
    ends_at: coupon.ends_at,
    is_active: isActive,
  };
}

export function formatCouponOffer(coupon: Pick<Coupon, "discount_type" | "discount_value" | "max_discount">): string {
  if (coupon.discount_type === "PERCENT") {
    const cap = coupon.max_discount == null ? "" : ` · max ${formatIDR(coupon.max_discount)}`;
    return `${coupon.discount_value}% off${cap}`;
  }
  return `${formatIDR(coupon.discount_value)} off`;
}

export function sortCoupons(coupons: Coupon[]): Coupon[] {
  return [...coupons].sort((left, right) => {
    if (left.is_active !== right.is_active) {
      return left.is_active ? -1 : 1;
    }
    return left.code.localeCompare(right.code);
  });
}
