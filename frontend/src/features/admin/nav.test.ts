import { describe, expect, it } from "vitest";

import { ADMIN_NAV_ITEMS, getAdminPageTitle, isAdminNavActive } from "./nav";

describe("ADMIN_NAV_ITEMS", () => {
  it("lists the admin destinations in sidebar order", () => {
    expect(ADMIN_NAV_ITEMS.map((item) => item.href)).toEqual([
      "/admin",
      "/admin/categories",
      "/admin/products",
      "/admin/orders",
      "/admin/returns",
      "/admin/shipping",
      "/admin/coupons",
      "/admin/reviews",
      "/admin/reports",
    ]);
  });
});

describe("isAdminNavActive", () => {
  it("marks Overview active only on the admin root", () => {
    expect(isAdminNavActive("/admin", "/admin")).toBe(true);
    expect(isAdminNavActive("/admin/products", "/admin")).toBe(false);
  });

  it("marks Products active on the list and detail routes", () => {
    expect(isAdminNavActive("/admin/products", "/admin/products")).toBe(true);
    expect(isAdminNavActive("/admin/products/abc", "/admin/products")).toBe(true);
    expect(isAdminNavActive("/admin/orders", "/admin/products")).toBe(false);
  });
});

describe("getAdminPageTitle", () => {
  it("maps list routes to their top-bar titles", () => {
    expect(getAdminPageTitle("/admin")).toBe("Overview");
    expect(getAdminPageTitle("/admin/categories")).toBe("Categories");
    expect(getAdminPageTitle("/admin/products")).toBe("Products");
    expect(getAdminPageTitle("/admin/orders")).toBe("Orders");
    expect(getAdminPageTitle("/admin/returns")).toBe("Returns");
    expect(getAdminPageTitle("/admin/shipping")).toBe("Shipping");
    expect(getAdminPageTitle("/admin/coupons")).toBe("Coupons");
    expect(getAdminPageTitle("/admin/reviews")).toBe("Reviews");
    expect(getAdminPageTitle("/admin/reports")).toBe("Reports");
  });

  it("uses Product for a product detail route", () => {
    expect(getAdminPageTitle("/admin/products/11111111-1111-1111-1111-111111111101")).toBe("Product");
  });

  it("uses Order for an order detail route", () => {
    expect(getAdminPageTitle("/admin/orders/SV-20261219081827-BE00746B")).toBe("Order");
  });
});
