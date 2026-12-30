import { describe, expect, it } from "vitest";

import {
  deactivateCouponConfirm,
  deactivateProductConfirm,
  deleteCategoryConfirm,
  deleteProductImageConfirm,
  deleteShippingRateConfirm,
  hideReviewConfirm,
  shipOrderConfirm,
} from "./confirm";

describe("admin confirm copy", () => {
  it("names the category, shipping city, coupon, and product in destructive confirms", () => {
    expect(deleteCategoryConfirm("Trail").title).toContain("Trail");
    expect(deleteShippingRateConfirm("Bandung").title).toContain("Bandung");
    expect(deactivateCouponConfirm("VAULT10").title).toContain("VAULT10");
    expect(deactivateProductConfirm("Vault Runner").title).toContain("Vault Runner");
  });

  it("keeps photo delete and review hide copy explicit", () => {
    expect(deleteProductImageConfirm().confirmLabel).toBe("Delete photo");
    expect(hideReviewConfirm("Vault Runner").description).toContain("Vault Runner");
  });

  it("includes the tracking number when confirming shipment", () => {
    const copy = shipOrderConfirm("SV-1001", "JNE123");
    expect(copy.title).toContain("SV-1001");
    expect(copy.description).toContain("JNE123");
    expect(copy.confirmLabel).toBe("Ship order");
  });
});
