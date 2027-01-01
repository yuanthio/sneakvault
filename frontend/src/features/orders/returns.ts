import { z } from "zod";

import { unicodeLength } from "@/lib/text-length";

export const RETURN_TYPES = ["RETURN", "EXCHANGE"] as const;
export const RETURN_STATUSES = ["PENDING", "APPROVED", "REJECTED", "COMPLETED"] as const;
export const REFUND_STATUSES = ["PROCESSING", "AWAITING_MANUAL", "FAILED", "SUCCEEDED"] as const;
export const REFUND_METHODS = ["MIDTRANS", "MANUAL"] as const;

export const RETURN_REASON_MIN = 10;
export const RETURN_REASON_MAX = 500;
export const ADMIN_NOTE_MAX = 500;
export const MANUAL_REFERENCE_MAX = 64;
export const RETURN_WINDOW_MS = 7 * 24 * 60 * 60 * 1000;

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export type ReturnType = (typeof RETURN_TYPES)[number];
export type ReturnStatus = (typeof RETURN_STATUSES)[number];
export type RefundStatus = (typeof REFUND_STATUSES)[number];
export type RefundMethod = (typeof REFUND_METHODS)[number];

export type ReturnItem = {
  id: string;
  order_item_id: string;
  quantity: number;
  product_name: string;
  size: string;
  unit_price: number;
  exchange_variant_id?: string;
  exchange_size?: string;
  is_resellable?: boolean | null;
  refund_amount: number;
};

export type Refund = {
  amount: number;
  method: string;
  status: string;
  manual_reference?: string;
  failure_reason?: string;
  refunded_at?: string | null;
};

export type ReturnRequest = {
  id: string;
  order_number: string;
  type: string;
  reason: string;
  status: string;
  admin_note?: string;
  decided_at?: string | null;
  received_at?: string | null;
  created_at: string;
  updated_at: string;
  items: ReturnItem[];
  refund?: Refund | null;
};

export type CreateReturnItemPayload = {
  order_item_id: string;
  quantity: number;
  exchange_variant_id?: string;
};

export type CreateReturnPayload = {
  type: ReturnType;
  reason: string;
  items: CreateReturnItemPayload[];
};

export type ReturnableOrderItem = {
  id: string;
  product_id: string;
  product_slug: string;
  product_name: string;
  product_variant_id: string;
  size: string;
  unit_price: number;
  quantity: number;
};

const reasonText = z
  .string()
  .trim()
  .refine((value) => unicodeLength(value) >= RETURN_REASON_MIN, "Reason must be 10 to 500 characters")
  .refine((value) => unicodeLength(value) <= RETURN_REASON_MAX, "Reason must be 10 to 500 characters");

export const createReturnItemSchema = z.object({
  order_item_id: z.string().regex(uuidPattern, "Select an order item"),
  quantity: z.number().int().min(1, "Quantity must be at least 1"),
  exchange_variant_id: z.string().regex(uuidPattern, "Select a replacement size").optional(),
});

export const createReturnSchema = z
  .object({
    type: z.enum(RETURN_TYPES),
    reason: reasonText,
    items: z.array(createReturnItemSchema).min(1, "Select at least one item"),
  })
  .superRefine((values, ctx) => {
    const seen = new Set<string>();
    values.items.forEach((item, index) => {
      if (seen.has(item.order_item_id)) {
        ctx.addIssue({
          code: "custom",
          path: ["items", index, "order_item_id"],
          message: "Each order item can be selected once",
        });
      }
      seen.add(item.order_item_id);
      if (values.type === "EXCHANGE" && !item.exchange_variant_id) {
        ctx.addIssue({
          code: "custom",
          path: ["items", index, "exchange_variant_id"],
          message: "Select a replacement size",
        });
      }
      if (values.type === "RETURN" && item.exchange_variant_id) {
        ctx.addIssue({
          code: "custom",
          path: ["items", index, "exchange_variant_id"],
          message: "Replacement size is only used for a size exchange",
        });
      }
    });
  });

export const rejectReturnSchema = z.object({
  admin_note: z
    .string()
    .trim()
    .refine((value) => unicodeLength(value) >= RETURN_REASON_MIN, "Rejection note must be 10 to 500 characters")
    .refine((value) => unicodeLength(value) <= ADMIN_NOTE_MAX, "Rejection note must be 10 to 500 characters"),
});

export const approveReturnSchema = z.object({
  admin_note: z
    .string()
    .trim()
    .refine((value) => unicodeLength(value) <= ADMIN_NOTE_MAX, "Note must be 500 characters or fewer"),
});

export const receiveReturnSchema = z.object({
  items: z
    .array(
      z.object({
        return_item_id: z.string().regex(uuidPattern, "Return item is required"),
        is_resellable: z.boolean(),
      }),
    )
    .min(1, "Mark every received item"),
});

export const manualReferenceSchema = z.object({
  manual_reference: z
    .string()
    .trim()
    .refine((value) => value.length > 0, "Transfer reference is required")
    .refine((value) => unicodeLength(value) <= MANUAL_REFERENCE_MAX, "Transfer reference must be 64 characters or fewer")
    .refine((value) => !/[\r\n]/.test(value), "Transfer reference cannot contain line breaks"),
});

export function isReturnType(value: string): value is ReturnType {
  return (RETURN_TYPES as readonly string[]).includes(value);
}

export function isReturnStatus(value: string): value is ReturnStatus {
  return (RETURN_STATUSES as readonly string[]).includes(value);
}

export function claimsReturnQuantity(status: string): boolean {
  return status === "PENDING" || status === "APPROVED" || status === "COMPLETED";
}

export function returnWindowOpen(deliveredAt: string | null | undefined, now: Date = new Date()): boolean {
  if (!deliveredAt) {
    return false;
  }
  const delivered = Date.parse(deliveredAt);
  if (!Number.isFinite(delivered)) {
    return false;
  }
  return now.getTime() <= delivered + RETURN_WINDOW_MS;
}

export function claimedReturnQuantity(orderItemId: string, returns: ReturnRequest[]): number {
  let claimed = 0;
  for (const request of returns) {
    if (!claimsReturnQuantity(request.status)) {
      continue;
    }
    for (const item of request.items) {
      if (item.order_item_id === orderItemId) {
        claimed += item.quantity;
      }
    }
  }
  return claimed;
}

export function remainingReturnQuantity(item: Pick<ReturnableOrderItem, "id" | "quantity">, returns: ReturnRequest[]): number {
  if (!item.id) {
    return 0;
  }
  return Math.max(0, item.quantity - claimedReturnQuantity(item.id, returns));
}

export function canRequestReturn(input: {
  status: string;
  deliveredAt?: string | null;
  items: Array<Pick<ReturnableOrderItem, "id" | "quantity">>;
  returns: ReturnRequest[];
  now?: Date;
}): boolean {
  if (input.status !== "DELIVERED" || !returnWindowOpen(input.deliveredAt, input.now)) {
    return false;
  }
  return input.items.some((item) => remainingReturnQuantity(item, input.returns) > 0);
}

export function eligibleExchangeVariants<T extends { id: string; price: number; stock: number }>(
  variants: T[],
  currentVariantId: string,
  unitPrice: number,
  quantity: number,
): T[] {
  return variants.filter(
    (variant) =>
      variant.id !== currentVariantId &&
      variant.price === unitPrice &&
      variant.stock >= quantity &&
      quantity > 0,
  );
}

export function buildCreateReturnPayload(input: {
  type: ReturnType;
  reason: string;
  items: CreateReturnItemPayload[];
}): CreateReturnPayload {
  const parsed = createReturnSchema.parse(input);
  return {
    type: parsed.type,
    reason: parsed.reason,
    items: parsed.items.map((item) => {
      const payload: CreateReturnItemPayload = {
        order_item_id: item.order_item_id,
        quantity: item.quantity,
      };
      if (parsed.type === "EXCHANGE" && item.exchange_variant_id) {
        payload.exchange_variant_id = item.exchange_variant_id;
      }
      return payload;
    }),
  };
}

export function returnStatusLabel(status: string): string {
  switch (status) {
    case "PENDING":
      return "Waiting for review";
    case "APPROVED":
      return "Approved, send the shoes back";
    case "REJECTED":
      return "Rejected";
    case "COMPLETED":
      return "Completed";
    default:
      return status;
  }
}

export function refundStatusLabel(status: string): string {
  switch (status) {
    case "PROCESSING":
      return "Refund in progress";
    case "AWAITING_MANUAL":
      return "Waiting for manual transfer";
    case "FAILED":
      return "Refund failed";
    case "SUCCEEDED":
      return "Refunded";
    default:
      return status;
  }
}

export function adminRefundActions(refund: Refund | null | undefined): {
  canRetry: boolean;
  canSwitchToManual: boolean;
  canCompleteManual: boolean;
} {
  if (!refund) {
    return { canRetry: false, canSwitchToManual: false, canCompleteManual: false };
  }
  const failedMidtrans = refund.method === "MIDTRANS" && refund.status === "FAILED";
  return {
    canRetry: failedMidtrans,
    canSwitchToManual: failedMidtrans,
    canCompleteManual: refund.method === "MANUAL" && refund.status === "AWAITING_MANUAL",
  };
}

export function parseAdminReturnStatus(value: string | null | undefined): string {
  const status = (value ?? "").trim().toUpperCase();
  return isReturnStatus(status) ? status : "";
}

export function adminReturnsPath(status: string, page: number): string {
  const params = new URLSearchParams({
    page: String(page),
    page_size: "20",
  });
  if (status) {
    params.set("status", status);
  }
  return `/admin/returns?${params.toString()}`;
}
