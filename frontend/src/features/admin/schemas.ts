import { z } from "zod";

import { unicodeLength } from "@/lib/text-length";

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Mirrors backend Slugify so an unusable slug is caught next to its input. */
export function categorySlugify(value: string): string {
  return value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

const categoryText = (label: string, max: number) =>
  z
    .string()
    .trim()
    .refine((value) => unicodeLength(value) <= max, `${label} must be at most ${max} characters`)
    .refine((value) => !value.includes("\u0000"), `${label} contains invalid characters`);

export const categorySchema = z
  .object({
    name: categoryText("Name", 80).refine((value) => unicodeLength(value) >= 2, "Name is required"),
    slug: categoryText("Slug", 80),
    description: categoryText("Description", 255),
    is_storefront: z.boolean(),
  })
  .superRefine((values, ctx) => {
    if (values.slug) {
      if (!categorySlugify(values.slug)) {
        ctx.addIssue({ code: "custom", path: ["slug"], message: "Slug needs at least one letter or number" });
      }
      return;
    }
    if (unicodeLength(values.name) >= 2 && !categorySlugify(values.name)) {
      ctx.addIssue({
        code: "custom",
        path: ["slug"],
        message: "Enter a slug with letters or numbers for this name",
      });
    }
  });

export const productSchema = z.object({
  category_id: z.string().regex(uuidPattern, "Select a category"),
  name: z.string().trim().min(2, "Name is required").max(120),
  slug: z.string().trim().max(120).optional().or(z.literal("")),
  brand: z.string().trim().min(2, "Brand is required").max(80),
  description: z
    .string()
    .trim()
    .refine((value) => {
      const length = unicodeLength(value);
      return length >= 20 && length <= 2000;
    }, "Description must be 20 to 2000 characters"),
  base_price: z.number().int().min(0, "Price must be >= 0"),
  is_active: z.boolean(),
});

export const variantSchema = z.object({
  size: z.string().trim().min(1, "Size is required").max(10),
  sku: z.string().trim().min(2, "SKU is required").max(40),
  stock: z.number().int().min(0, "Stock must be >= 0"),
  price_override: z.union([z.number().int().min(0), z.literal("")]).optional(),
});

export const shippingRateSchema = z.object({
  city: z.string().trim().min(2, "City is required").max(100),
  fee: z
    .string()
    .trim()
    .min(1, "Fee is required")
    .regex(/^\d+$/, "Fee must be a whole rupiah amount")
    .transform((value) => Number(value))
    .refine((value) => value <= 50_000_000, "Fee must be between 0 and 50000000"),
  is_default: z.boolean(),
});

const wholeNumber = (label: string) =>
  z
    .string()
    .trim()
    .min(1, `${label} is required`)
    .regex(/^\d+$/, `${label} must be a whole number`);

const optionalWholeNumber = (label: string) =>
  z
    .string()
    .trim()
    .refine((value) => value === "" || /^\d+$/.test(value), `${label} must be a whole number`);

const datetimeLocal = (label: string) =>
  z
    .string()
    .trim()
    .min(1, `${label} is required`)
    .regex(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2})?$/, `${label} is invalid`);

export const couponSchema = z
  .object({
    code: z
      .string()
      .trim()
      .min(3, "Code must be 3 to 40 characters")
      .max(40, "Code must be 3 to 40 characters")
      .regex(/^[A-Za-z0-9_-]+$/, "Code may contain letters, numbers, hyphen, or underscore"),
    discount_type: z.enum(["PERCENT", "FIXED"]),
    discount_value: wholeNumber("Discount value"),
    min_subtotal: wholeNumber("Minimum subtotal"),
    max_discount: optionalWholeNumber("Maximum discount"),
    usage_limit: optionalWholeNumber("Usage limit"),
    per_user_limit: wholeNumber("Per-member limit"),
    starts_at: datetimeLocal("Start time"),
    ends_at: datetimeLocal("End time"),
    is_active: z.boolean(),
  })
  .superRefine((values, ctx) => {
    const discountValue = Number(values.discount_value);
    const minSubtotal = Number(values.min_subtotal);
    const perUserLimit = Number(values.per_user_limit);
    const maxDiscount = values.max_discount === "" ? null : Number(values.max_discount);
    const usageLimit = values.usage_limit === "" ? null : Number(values.usage_limit);

    if (discountValue < 1 || discountValue > 500_000_000) {
      ctx.addIssue({
        code: "custom",
        path: ["discount_value"],
        message: "Discount value must be between 1 and 500000000",
      });
    }
    if (values.discount_type === "PERCENT" && discountValue > 100) {
      ctx.addIssue({
        code: "custom",
        path: ["discount_value"],
        message: "Percent discount must be between 1 and 100",
      });
    }
    if (minSubtotal > 500_000_000) {
      ctx.addIssue({
        code: "custom",
        path: ["min_subtotal"],
        message: "Minimum subtotal must be between 0 and 500000000",
      });
    }
    if (maxDiscount !== null && (maxDiscount < 1 || maxDiscount > 500_000_000)) {
      ctx.addIssue({
        code: "custom",
        path: ["max_discount"],
        message: "Maximum discount must be between 1 and 500000000",
      });
    }
    if (usageLimit !== null && (usageLimit < 1 || usageLimit > 1_000_000)) {
      ctx.addIssue({
        code: "custom",
        path: ["usage_limit"],
        message: "Usage limit must be between 1 and 1000000",
      });
    }
    if (perUserLimit < 1 || perUserLimit > 1_000) {
      ctx.addIssue({
        code: "custom",
        path: ["per_user_limit"],
        message: "Per-member limit must be between 1 and 1000",
      });
    }
    if (values.starts_at && values.ends_at) {
      const startsAt = new Date(values.starts_at).getTime();
      const endsAt = new Date(values.ends_at).getTime();
      if (!Number.isFinite(startsAt) || !Number.isFinite(endsAt) || endsAt <= startsAt) {
        ctx.addIssue({
          code: "custom",
          path: ["ends_at"],
          message: "End time must be after the start time",
        });
      }
    }
  });

export type CategoryValues = z.infer<typeof categorySchema>;
export type ProductValues = z.infer<typeof productSchema>;
export type VariantValues = z.infer<typeof variantSchema>;
export type ShippingRateFormValues = z.input<typeof shippingRateSchema>;
export type ShippingRateValues = z.output<typeof shippingRateSchema>;
export type CouponFormValues = z.infer<typeof couponSchema>;
