import { z } from "zod";

import { nextFulfillmentStatus } from "@/features/orders/status";

export const trackingNumberSchema = z
  .string()
  .trim()
  .min(1, "Tracking number is required")
  .max(64, "Tracking number must be 64 characters or fewer");

export const fulfillmentFormSchema = z
  .object({
    status: z.enum(["PROCESSING", "SHIPPED", "DELIVERED"]),
    tracking_number: z.string().optional(),
  })
  .superRefine((value, ctx) => {
    if (value.status !== "SHIPPED") {
      return;
    }
    const parsed = trackingNumberSchema.safeParse(value.tracking_number ?? "");
    if (!parsed.success) {
      ctx.addIssue({
        code: "custom",
        path: ["tracking_number"],
        message: parsed.error.issues[0]?.message ?? "Tracking number is required",
      });
    }
  });

export type FulfillmentFormValues = z.infer<typeof fulfillmentFormSchema>;

export function buildFulfillmentPayload(
  currentStatus: string,
  trackingNumber: string,
): { status: "PROCESSING" | "SHIPPED" | "DELIVERED"; tracking_number?: string } | { error: string } {
  const nextStatus = nextFulfillmentStatus(currentStatus);
  if (!nextStatus) {
    return { error: "This order cannot advance fulfillment." };
  }

  const parsed = fulfillmentFormSchema.safeParse({
    status: nextStatus,
    tracking_number: trackingNumber,
  });
  if (!parsed.success) {
    return { error: parsed.error.issues[0]?.message ?? "Invalid fulfillment payload" };
  }

  if (nextStatus === "SHIPPED") {
    return { status: nextStatus, tracking_number: trackingNumberSchema.parse(trackingNumber) };
  }
  return { status: nextStatus };
}
