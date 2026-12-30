import { describe, expect, it } from "vitest";

import { deleteAddressConfirmCopy } from "./address-confirm";

describe("deleteAddressConfirmCopy", () => {
  it("names the recipient in the confirmation copy", () => {
    expect(deleteAddressConfirmCopy("  Raka  ")).toEqual({
      title: "Delete this address?",
      description: "This removes the shipping address for Raka. Checkout will need another destination.",
      confirmLabel: "Delete address",
    });
  });

  it("falls back when the recipient name is blank and clips long names", () => {
    expect(deleteAddressConfirmCopy("   ").description).toContain("this recipient");
    expect(deleteAddressConfirmCopy("A".repeat(60)).description).toContain(`${"A".repeat(48)}…`);
  });
});
