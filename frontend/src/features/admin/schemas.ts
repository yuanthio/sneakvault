import { z } from "zod";

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const categorySchema = z.object({
  name: z.string().trim().min(2, "Name is required").max(80),
  slug: z.string().trim().max(80).optional().or(z.literal("")),
  description: z.string().trim().max(255).optional().or(z.literal("")),
});

export const productSchema = z.object({
  category_id: z.string().regex(uuidPattern, "Select a category"),
  name: z.string().trim().min(2, "Name is required").max(120),
  slug: z.string().trim().max(120).optional().or(z.literal("")),
  brand: z.string().trim().min(2, "Brand is required").max(80),
  description: z.string().trim().max(2000).optional().or(z.literal("")),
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

export type CategoryValues = z.infer<typeof categorySchema>;
export type ProductValues = z.infer<typeof productSchema>;
export type VariantValues = z.infer<typeof variantSchema>;
export type ShippingRateFormValues = z.input<typeof shippingRateSchema>;
export type ShippingRateValues = z.output<typeof shippingRateSchema>;
