export const REPORT_DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;
export const MAX_REPORT_RANGE_DAYS = 366;
export const REPORT_LIST_LIMIT = 10;

const STORE_OFFSET_MS = 7 * 60 * 60 * 1000;

export type ReportDateRange = {
  startDate: string;
  endDate: string;
};

export type ReportRangeResult =
  | { ok: true; range: ReportDateRange }
  | { ok: false; message: string };

/** Store calendar date in WIB. The store offset is fixed, matching the backend report window. */
export function storeCalendarDate(now: Date = new Date()): string {
  const shifted = new Date(now.getTime() + STORE_OFFSET_MS);
  return formatUtcDate(shifted);
}

export function defaultReportRange(now: Date = new Date()): ReportDateRange {
  const endDate = storeCalendarDate(now);
  return {
    startDate: `${endDate.slice(0, 7)}-01`,
    endDate,
  };
}

export function parseReportDate(value: string): Date | null {
  const trimmed = value.trim();
  if (!REPORT_DATE_PATTERN.test(trimmed)) {
    return null;
  }
  const [year, month, day] = trimmed.split("-").map(Number);
  const utc = new Date(Date.UTC(year, month - 1, day));
  if (
    utc.getUTCFullYear() !== year ||
    utc.getUTCMonth() !== month - 1 ||
    utc.getUTCDate() !== day
  ) {
    return null;
  }
  return utc;
}

export function validateReportRange(startDate: string, endDate: string): ReportRangeResult {
  const start = startDate.trim();
  const end = endDate.trim();
  if (!start || !end) {
    return { ok: false, message: "Start date and end date are required." };
  }

  const startDay = parseReportDate(start);
  const endDay = parseReportDate(end);
  if (!startDay || !endDay) {
    return { ok: false, message: "Dates must use YYYY-MM-DD." };
  }
  if (endDay.getTime() < startDay.getTime()) {
    return { ok: false, message: "End date must be on or after the start date." };
  }

  const inclusiveDays = Math.round((endDay.getTime() - startDay.getTime()) / 86_400_000) + 1;
  if (inclusiveDays > MAX_REPORT_RANGE_DAYS) {
    return { ok: false, message: "Report range cannot exceed 366 days." };
  }

  return { ok: true, range: { startDate: start, endDate: end } };
}

export function buildAdminReportsPath(range: ReportDateRange): string {
  const params = new URLSearchParams({
    start_date: range.startDate,
    end_date: range.endDate,
  });
  return `/admin/reports?${params.toString()}`;
}

export function reportRevenueMatches(report: {
  revenue: number;
  items_subtotal: number;
  discount_amount: number;
  shipping_fee: number;
}): boolean {
  return report.revenue === report.items_subtotal - report.discount_amount + report.shipping_fee;
}

export function reportNetRevenueMatches(report: {
  revenue: number;
  refund_amount: number;
  net_revenue: number;
}): boolean {
  return report.net_revenue === report.revenue - report.refund_amount;
}

export function displayedLineSubtotal(products: Array<{ line_subtotal: number }>): number {
  return products.reduce((sum, product) => sum + product.line_subtotal, 0);
}

export function reportListIsCapped(count: number): boolean {
  return count >= REPORT_LIST_LIMIT;
}

// A full list must equal the product subtotal. A capped list may be smaller, but never larger.
export function productLineSubtotalMatches(
  products: Array<{ line_subtotal: number }>,
  itemsSubtotal: number,
): boolean {
  const shown = displayedLineSubtotal(products);
  if (shown > itemsSubtotal) {
    return false;
  }
  if (shown === itemsSubtotal) {
    return true;
  }
  return reportListIsCapped(products.length);
}

function formatUtcDate(value: Date): string {
  const year = value.getUTCFullYear();
  const month = String(value.getUTCMonth() + 1).padStart(2, "0");
  const day = String(value.getUTCDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}
