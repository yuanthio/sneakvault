import { describe, expect, it } from "vitest";

import { buildAdminOrdersPath, parseAdminOrderFilters } from "./order-filters";

describe("parseAdminOrderFilters", () => {
  it("keeps a known status and trims the order number", () => {
    expect(parseAdminOrderFilters({ status: " paid ", orderNumber: "  SV-100  " })).toEqual({
      status: "PAID",
      orderNumber: "SV-100",
    });
  });

  it("keeps fulfillment statuses in the admin filter", () => {
    expect(parseAdminOrderFilters({ status: "SHIPPED", orderNumber: "" })).toEqual({
      status: "SHIPPED",
      orderNumber: "",
    });
  });

  it("drops an unknown status so the list stays unfiltered by status", () => {
    expect(parseAdminOrderFilters({ status: "REFUNDED", orderNumber: "" })).toEqual({
      status: "",
      orderNumber: "",
    });
  });
});

describe("buildAdminOrdersPath", () => {
  it("includes pagination and omits empty filters", () => {
    expect(buildAdminOrdersPath(2, 20, { status: "", orderNumber: "" })).toBe(
      "/admin/orders?page=2&page_size=20",
    );
  });

  it("adds status and order_number query params", () => {
    expect(buildAdminOrdersPath(1, 20, { status: "PAID", orderNumber: "SV-PAID" })).toBe(
      "/admin/orders?page=1&page_size=20&status=PAID&order_number=SV-PAID",
    );
  });
});
