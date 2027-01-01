import { describe, expect, it } from "vitest";

import {
  buildAdminReportsPath,
  defaultReportRange,
  displayedLineSubtotal,
  parseReportDate,
  productLineSubtotalMatches,
  reportListIsCapped,
  reportNetRevenueMatches,
  reportRevenueMatches,
  storeCalendarDate,
  validateReportRange,
} from "./reports";

describe("storeCalendarDate", () => {
  it("uses the WIB store day instead of the UTC calendar day", () => {
    expect(storeCalendarDate(new Date("2026-12-24T16:30:00.000Z"))).toBe("2026-12-24");
    expect(storeCalendarDate(new Date("2026-12-24T17:00:00.000Z"))).toBe("2026-12-25");
  });
});

describe("defaultReportRange", () => {
  it("starts on the first store day of the current month", () => {
    expect(defaultReportRange(new Date("2026-12-25T03:00:00.000Z"))).toEqual({
      startDate: "2026-12-01",
      endDate: "2026-12-25",
    });
  });
});

describe("parseReportDate", () => {
  it("accepts a real calendar date and rejects impossible dates", () => {
    expect(parseReportDate("2026-12-25")?.toISOString()).toBe("2026-12-25T00:00:00.000Z");
    expect(parseReportDate("2026-02-29")).toBeNull();
    expect(parseReportDate("2026-12-25T00:00:00Z")).toBeNull();
  });
});

describe("validateReportRange", () => {
  it("accepts an inclusive leap-year window of 366 days", () => {
    expect(validateReportRange("2024-01-01", "2024-12-31")).toEqual({
      ok: true,
      range: { startDate: "2024-01-01", endDate: "2024-12-31" },
    });
  });

  it("rejects missing, reversed, and oversized ranges", () => {
    expect(validateReportRange("", "2026-12-25").ok).toBe(false);
    expect(validateReportRange("2026-12-26", "2026-12-25")).toEqual({
      ok: false,
      message: "End date must be on or after the start date.",
    });
    expect(validateReportRange("2025-01-01", "2026-01-02")).toEqual({
      ok: false,
      message: "Report range cannot exceed 366 days.",
    });
  });
});

describe("buildAdminReportsPath", () => {
  it("encodes the validated date filter", () => {
    expect(buildAdminReportsPath({ startDate: "2026-12-01", endDate: "2026-12-25" })).toBe(
      "/admin/reports?start_date=2026-12-01&end_date=2026-12-25",
    );
  });
});

describe("report money helpers", () => {
  it("matches revenue to subtotal, discount, and shipping", () => {
    expect(
      reportRevenueMatches({
        revenue: 23_698_400,
        items_subtotal: 23_983_000,
        discount_amount: 349_600,
        shipping_fee: 65_000,
      }),
    ).toBe(true);
    expect(
      reportRevenueMatches({
        revenue: 23_983_000,
        items_subtotal: 23_983_000,
        discount_amount: 349_600,
        shipping_fee: 65_000,
      }),
    ).toBe(false);
  });

  it("matches net revenue to gross revenue minus succeeded refunds", () => {
    expect(
      reportNetRevenueMatches({
        revenue: 23_698_400,
        refund_amount: 100_000,
        net_revenue: 23_598_400,
      }),
    ).toBe(true);
    expect(
      reportNetRevenueMatches({
        revenue: 100_000,
        refund_amount: 150_000,
        net_revenue: -50_000,
      }),
    ).toBe(true);
    expect(
      reportNetRevenueMatches({
        revenue: 100_000,
        refund_amount: 10_000,
        net_revenue: 100_000,
      }),
    ).toBe(false);
  });

  it("sums displayed pre-coupon line amounts", () => {
    expect(displayedLineSubtotal([{ line_subtotal: 200_000 }, { line_subtotal: 150_000 }])).toBe(350_000);
  });

  it("requires an exact line-subtotal match when the product list is complete", () => {
    const tenProducts = Array.from({ length: 10 }, () => ({ line_subtotal: 100 }));
    expect(productLineSubtotalMatches(tenProducts, 1_000)).toBe(true);
    expect(productLineSubtotalMatches(tenProducts, 1_200)).toBe(true);
    expect(productLineSubtotalMatches(tenProducts.slice(0, 9), 1_000)).toBe(false);
    expect(productLineSubtotalMatches(tenProducts, 900)).toBe(false);
  });

  it("marks a report list as capped at the backend limit", () => {
    expect(reportListIsCapped(9)).toBe(false);
    expect(reportListIsCapped(10)).toBe(true);
  });
});
