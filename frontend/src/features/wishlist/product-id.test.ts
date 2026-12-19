import { describe, expect, it } from "vitest";

import { isWishlistProductId } from "./product-id";

describe("isWishlistProductId", () => {
  it("accepts a UUID product id", () => {
    expect(isWishlistProductId("22222222-2222-2222-2222-222222222201")).toBe(true);
  });

  it("rejects empty or malformed ids", () => {
    expect(isWishlistProductId("")).toBe(false);
    expect(isWishlistProductId("vault-runner-pro")).toBe(false);
  });
});
