import { describe, expect, it } from "vitest";

import {
  adminOrdersPagePath,
  currentMonthReportRange,
  dashboardOrderTotal,
  lowStockChartRows,
  orderStatusChartRows,
  orderStatusPieRows,
  safeNonNegativeInt,
} from "./dashboard";
import type { LowStockVariant } from "./types";

const lowStock = (overrides: Partial<LowStockVariant> = {}): LowStockVariant => ({
  product_id: "11111111-1111-1111-1111-111111111101",
  product_name: "Court Low",
  product_slug: "court-low",
  variant_id: "22222222-2222-2222-2222-222222222201",
  size: "42",
  sku: "CL-42",
  stock: 2,
  ...overrides,
});

describe("currentMonthReportRange", () => {
  it("uses the first WIB store day of the current month through today", () => {
    expect(currentMonthReportRange(new Date("2026-12-25T03:00:00.000Z"))).toEqual({
      startDate: "2026-12-01",
      endDate: "2026-12-25",
    });
  });

  it("rolls to the next store month after 17:00 UTC", () => {
    expect(currentMonthReportRange(new Date("2026-12-31T17:00:00.000Z"))).toEqual({
      startDate: "2027-01-01",
      endDate: "2027-01-01",
    });
  });
});

describe("orderStatusChartRows", () => {
  it("fills every known status and ignores unknown or invalid counts", () => {
    const rows = orderStatusChartRows({
      PAID: 4,
      pending: 9,
      REFUNDED: 3,
      SHIPPED: -2,
      DELIVERED: Number.NaN,
    });

    expect(rows.map((row) => row.status)).toEqual([
      "PENDING",
      "PAID",
      "PROCESSING",
      "SHIPPED",
      "DELIVERED",
      "EXPIRED",
      "FAILED",
      "CANCELLED",
    ]);
    expect(rows.find((row) => row.status === "PAID")?.count).toBe(4);
    expect(rows.find((row) => row.status === "PENDING")?.count).toBe(0);
    expect(rows.find((row) => row.status === "SHIPPED")?.count).toBe(0);
    expect(dashboardOrderTotal(rows)).toBe(4);
    expect(orderStatusPieRows(rows).map((row) => row.status)).toEqual(["PAID"]);
  });
});

describe("lowStockChartRows", () => {
  it("keeps only variants at or below the threshold, lowest stock first", () => {
    const rows = lowStockChartRows([
      lowStock({ variant_id: "a", product_name: "High", stock: 8 }),
      lowStock({ variant_id: "b", product_name: "Zero", stock: 0, size: "41" }),
      lowStock({ variant_id: "c", product_name: "Low", stock: 3, size: "40" }),
    ]);

    expect(rows.map((row) => row.variant_id)).toEqual(["b", "c"]);
  });
});

describe("adminOrdersPagePath", () => {
  it("builds a status filter link and drops unknown statuses", () => {
    expect(adminOrdersPagePath({ status: "paid" })).toBe("/admin/orders?status=PAID");
    expect(adminOrdersPagePath({ status: "REFUNDED" })).toBe("/admin/orders");
    expect(adminOrdersPagePath({ status: "SHIPPED", orderNumber: " SV-1 " })).toBe(
      "/admin/orders?status=SHIPPED&order_number=SV-1",
    );
  });
});

describe("safeNonNegativeInt", () => {
  it("floors valid counts and zeros everything else", () => {
    expect(safeNonNegativeInt(3.9)).toBe(3);
    expect(safeNonNegativeInt(-1)).toBe(0);
    expect(safeNonNegativeInt("4")).toBe(0);
  });
});
