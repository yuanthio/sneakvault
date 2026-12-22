import { describe, expect, it } from "vitest";

import { buildFulfillmentPayload, fulfillmentFormSchema, trackingNumberSchema } from "./fulfillment";

describe("trackingNumberSchema", () => {
  it("accepts a trimmed tracking number", () => {
    expect(trackingNumberSchema.parse("  JX-9988  ")).toBe("JX-9988");
  });

  it("rejects blank tracking numbers", () => {
    expect(trackingNumberSchema.safeParse("   ").success).toBe(false);
  });

  it("rejects tracking numbers longer than 64 characters", () => {
    expect(trackingNumberSchema.safeParse("A".repeat(65)).success).toBe(false);
    expect(trackingNumberSchema.parse("A".repeat(64))).toHaveLength(64);
  });
});

describe("fulfillmentFormSchema", () => {
  it("requires tracking when marking shipped", () => {
    const result = fulfillmentFormSchema.safeParse({ status: "SHIPPED", tracking_number: "" });
    expect(result.success).toBe(false);
  });

  it("accepts processing without tracking", () => {
    expect(fulfillmentFormSchema.safeParse({ status: "PROCESSING" }).success).toBe(true);
  });
});

describe("buildFulfillmentPayload", () => {
  it("only advances to the next legal status", () => {
    expect(buildFulfillmentPayload("PAID", "")).toEqual({ status: "PROCESSING" });
    expect(buildFulfillmentPayload("PROCESSING", "JX-1")).toEqual({
      status: "SHIPPED",
      tracking_number: "JX-1",
    });
    expect(buildFulfillmentPayload("SHIPPED", "")).toEqual({ status: "DELIVERED" });
  });

  it("rejects skip, pending, and missing tracking", () => {
    expect(buildFulfillmentPayload("PENDING", "")).toEqual({
      error: "This order cannot advance fulfillment.",
    });
    expect(buildFulfillmentPayload("PROCESSING", "  ")).toEqual({
      error: "Tracking number is required",
    });
  });
});
