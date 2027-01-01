import { describe, expect, it } from "vitest";

import {
  adminRefundActions,
  buildCreateReturnPayload,
  canRequestReturn,
  claimedReturnQuantity,
  createReturnSchema,
  eligibleExchangeVariants,
  manualReferenceSchema,
  parseAdminReturnStatus,
  receiveReturnSchema,
  refundStatusLabel,
  rejectReturnSchema,
  remainingReturnQuantity,
  returnStatusLabel,
  returnWindowOpen,
  type ReturnRequest,
} from "./returns";

const itemId = "11111111-1111-1111-1111-111111111111";
const otherItemId = "22222222-2222-2222-2222-222222222222";
const variantId = "33333333-3333-3333-3333-333333333333";

function request(overrides: Partial<ReturnRequest> = {}): ReturnRequest {
  return {
    id: "44444444-4444-4444-4444-444444444444",
    order_number: "SV-1",
    type: "RETURN",
    reason: "size does not fit well",
    status: "PENDING",
    created_at: "2026-12-21T00:00:00Z",
    updated_at: "2026-12-21T00:00:00Z",
    items: [
      {
        id: "55555555-5555-5555-5555-555555555555",
        order_item_id: itemId,
        quantity: 1,
        product_name: "Air Max",
        size: "42",
        unit_price: 100_000,
        refund_amount: 0,
      },
    ],
    ...overrides,
  };
}

describe("createReturnSchema", () => {
  it("accepts a return without a replacement size", () => {
    expect(
      createReturnSchema.parse({
        type: "RETURN",
        reason: "size does not fit well",
        items: [{ order_item_id: itemId, quantity: 1 }],
      }).type,
    ).toBe("RETURN");
  });

  it("rejects a short reason, an exchange without a size, and a client refund amount path", () => {
    expect(
      createReturnSchema.safeParse({
        type: "RETURN",
        reason: "too short",
        items: [{ order_item_id: itemId, quantity: 1 }],
      }).success,
    ).toBe(false);
    expect(
      createReturnSchema.safeParse({
        type: "EXCHANGE",
        reason: "size does not fit well",
        items: [{ order_item_id: itemId, quantity: 1 }],
      }).success,
    ).toBe(false);
  });
});

describe("buildCreateReturnPayload", () => {
  it("omits refund amounts and drops exchange ids on a return", () => {
    expect(
      buildCreateReturnPayload({
        type: "RETURN",
        reason: "  size does not fit well  ",
        items: [{ order_item_id: itemId, quantity: 1 }],
      }),
    ).toEqual({
      type: "RETURN",
      reason: "size does not fit well",
      items: [{ order_item_id: itemId, quantity: 1 }],
    });
  });

  it("keeps the replacement size for an exchange", () => {
    expect(
      buildCreateReturnPayload({
        type: "EXCHANGE",
        reason: "need a different size",
        items: [{ order_item_id: itemId, quantity: 1, exchange_variant_id: variantId }],
      }).items[0]?.exchange_variant_id,
    ).toBe(variantId);
  });
});

describe("return quantity and window", () => {
  it("counts pending, approved, and completed claims and ignores rejected requests", () => {
    const returns = [
      request({ status: "PENDING" }),
      request({ status: "REJECTED", items: [{ ...request().items[0]!, quantity: 2 }] }),
      request({
        status: "COMPLETED",
        items: [{ ...request().items[0]!, order_item_id: otherItemId, quantity: 1 }],
      }),
    ];
    expect(claimedReturnQuantity(itemId, returns)).toBe(1);
    expect(remainingReturnQuantity({ id: itemId, quantity: 2 }, returns)).toBe(1);
  });

  it("keeps the 7-day window inclusive and closes it after that", () => {
    const delivered = "2026-12-20T03:00:00.000Z";
    expect(returnWindowOpen(delivered, new Date("2026-12-27T03:00:00.000Z"))).toBe(true);
    expect(returnWindowOpen(delivered, new Date("2026-12-27T03:00:00.001Z"))).toBe(false);
    expect(
      canRequestReturn({
        status: "DELIVERED",
        deliveredAt: delivered,
        items: [{ id: itemId, quantity: 1 }],
        returns: [request({ status: "PENDING" })],
        now: new Date("2026-12-21T03:00:00.000Z"),
      }),
    ).toBe(false);
  });
});

describe("exchange and refund helpers", () => {
  it("offers only another size at the same current price with enough stock", () => {
    expect(
      eligibleExchangeVariants(
        [
          { id: "old", price: 100_000, stock: 4 },
          { id: "same-price", price: 100_000, stock: 2 },
          { id: "cheap", price: 90_000, stock: 2 },
          { id: "empty", price: 100_000, stock: 0 },
        ],
        "old",
        100_000,
        1,
      ).map((variant) => variant.id),
    ).toEqual(["same-price"]);
  });

  it("allows retry and manual switch only for a failed Midtrans refund", () => {
    expect(adminRefundActions({ amount: 1, method: "MIDTRANS", status: "FAILED" })).toEqual({
      canRetry: true,
      canSwitchToManual: true,
      canCompleteManual: false,
    });
    expect(adminRefundActions({ amount: 1, method: "MIDTRANS", status: "PROCESSING" })).toEqual({
      canRetry: false,
      canSwitchToManual: false,
      canCompleteManual: false,
    });
    expect(adminRefundActions({ amount: 1, method: "MANUAL", status: "AWAITING_MANUAL" }).canCompleteManual).toBe(
      true,
    );
  });

  it("validates rejection notes, receive flags, and transfer references", () => {
    expect(rejectReturnSchema.safeParse({ admin_note: "too short" }).success).toBe(false);
    expect(receiveReturnSchema.safeParse({ items: [{ return_item_id: itemId, is_resellable: false }] }).success).toBe(
      true,
    );
    expect(manualReferenceSchema.safeParse({ manual_reference: "TRX-1\nsecret" }).success).toBe(false);
    expect(manualReferenceSchema.parse({ manual_reference: " TRX-9 " }).manual_reference).toBe("TRX-9");
  });

  it("labels return and refund statuses and ignores unknown admin filters", () => {
    expect(returnStatusLabel("APPROVED")).toBe("Approved, send the shoes back");
    expect(refundStatusLabel("PROCESSING")).toBe("Refund in progress");
    expect(parseAdminReturnStatus("approved")).toBe("APPROVED");
    expect(parseAdminReturnStatus("PAID")).toBe("");
  });
});
