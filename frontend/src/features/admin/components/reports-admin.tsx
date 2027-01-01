"use client";

import { useEffect, useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import { useAdminReportQuery } from "../hooks";
import { AdminPageSkeleton } from "./admin-list-skeleton";
import {
  defaultReportRange,
  displayedLineSubtotal,
  productLineSubtotalMatches,
  reportListIsCapped,
  reportNetRevenueMatches,
  reportRevenueMatches,
  validateReportRange,
  type ReportDateRange,
} from "../reports";

export function ReportsAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [appliedRange, setAppliedRange] = useState<ReportDateRange | null>(null);
  const [rangeError, setRangeError] = useState<string | null>(null);
  const isAdmin = Boolean(accessToken) && user?.role === "admin";
  const reportQuery = useAdminReportQuery(appliedRange, isAdmin);

  useEffect(() => {
    // Default dates are computed after mount so SSR HTML does not depend on the current clock.
    const range = defaultReportRange();
    setStartDate(range.startDate);
    setEndDate(range.endDate);
    setAppliedRange(range);
  }, []);
  const report = reportQuery.data;
  const moneyMatches = report ? reportRevenueMatches(report) : false;
  const netMatches = report ? reportNetRevenueMatches(report) : false;
  const shownLineSubtotal = report ? displayedLineSubtotal(report.top_products) : 0;
  const productListCapped = report ? reportListIsCapped(report.top_products.length) : false;
  const sizeListCapped = report ? reportListIsCapped(report.sold_out_sizes.length) : false;
  const lineSubtotalMatches = report
    ? productLineSubtotalMatches(report.top_products, report.items_subtotal)
    : false;
  const productLinesArePartial = report != null && shownLineSubtotal < report.items_subtotal;

  const applyRange = () => {
    const result = validateReportRange(startDate, endDate);
    if (!result.ok) {
      setRangeError(result.message);
      setAppliedRange(null);
      return;
    }
    setRangeError(null);
    setAppliedRange(result.range);
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
          Reports
        </h1>
        <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
          Paid orders only: PAID, PROCESSING, SHIPPED, and DELIVERED. Dates use the store calendar in
          WIB. This page only reads sales data.
        </p>
      </FadeIn>

      <form
        className="grid gap-4 border border-border bg-white p-6 sm:grid-cols-[1fr_1fr_auto]"
        onSubmit={(event) => {
          event.preventDefault();
          applyRange();
        }}
      >
        <div className="space-y-2">
          <Label htmlFor="report-start-date">Start date</Label>
          <Input
            id="report-start-date"
            type="date"
            value={startDate}
            onChange={(event) => setStartDate(event.target.value)}
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="report-end-date">End date</Label>
          <Input
            id="report-end-date"
            type="date"
            value={endDate}
            onChange={(event) => setEndDate(event.target.value)}
          />
        </div>
        <div className="flex items-end">
          <Button type="submit">Apply range</Button>
        </div>
        {rangeError ? <p className="text-sm text-destructive sm:col-span-3">{rangeError}</p> : null}
      </form>

      {reportQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(reportQuery.error)}</p>
      ) : null}
      {!report && !reportQuery.isError && !rangeError && (appliedRange === null || reportQuery.isFetching) ? (
        <AdminPageSkeleton />
      ) : null}

      {report ? (
        <p className="text-sm text-muted-foreground">
          Showing {report.start_date} to {report.end_date}.
        </p>
      ) : null}

      {report && !moneyMatches ? (
        <p className="text-sm text-destructive">
          Revenue does not match subtotal, discount, and shipping. The figures below are not
          reconciled.
        </p>
      ) : null}
      {report && !lineSubtotalMatches ? (
        <p className="text-sm text-destructive">
          Displayed product line amounts do not match the product subtotal.
        </p>
      ) : null}
      {report && !netMatches ? (
        <p className="text-sm text-destructive">
          Net revenue does not match revenue minus refunds. The figures below are not reconciled.
        </p>
      ) : null}

      {report ? (
        <>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <ReportCard label="Revenue" value={formatIDR(report.revenue)} />
        <ReportCard label="Paid orders" value={String(report.paid_order_count)} />
        <ReportCard label="Product subtotal" value={formatIDR(report.items_subtotal)} />
        <ReportCard label="Coupon discount" value={formatIDR(report.discount_amount)} />
        <ReportCard label="Shipping" value={formatIDR(report.shipping_fee)} />
        <ReportCard label="Refunds" value={formatIDR(report.refund_amount)} />
        <ReportCard label="Net revenue" value={formatIDR(report.net_revenue)} />
      </div>

      {moneyMatches ? (
        <p className="text-sm text-muted-foreground">
          Revenue stays the gross amount: product subtotal minus coupon discount plus shipping.
          Refunds count succeeded returns in this range. Net revenue is revenue minus refunds and can
          be negative. Pending, cancelled, expired, and failed orders are excluded.
        </p>
      ) : null}

      <section className="space-y-3">
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Top products</h2>
        <p className="text-sm text-muted-foreground">
          Ranked by quantity sold. Line amounts are before coupon discount and do not include
          shipping.
          {!productLinesArePartial
            ? ` Displayed line amounts total ${formatIDR(shownLineSubtotal)}.`
            : null}
          {productLinesArePartial && productListCapped
            ? " Only the top 10 products are listed, so those line amounts are lower than the product subtotal."
            : null}
        </p>
        <div className="space-y-3">
          {report.top_products.map((product) => (
            <div
              key={product.product_id}
              className="flex flex-col gap-2 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between"
            >
              <div>
                <p className="font-medium">{product.product_name}</p>
                <p className="text-sm text-muted-foreground">{product.sold_quantity} sold</p>
              </div>
              <p className="text-sm font-semibold tabular-nums">{formatIDR(product.line_subtotal)}</p>
            </div>
          ))}
        </div>
        {report.top_products.length === 0 ? (
          <p className="text-sm text-muted-foreground">No paid product sales in this range.</p>
        ) : null}
      </section>

      <section className="space-y-3">
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">
          Most sold-out sizes
        </h2>
        <p className="text-sm text-muted-foreground">
          Historical stock is not stored. This list ranks sizes by quantity sold on paid orders, not
          by current inventory.
          {sizeListCapped ? " Only the top 10 sizes are listed." : null}
        </p>
        <div className="space-y-3">
          {report.sold_out_sizes.map((size) => (
            <div
              key={size.variant_id}
              className="flex flex-col gap-2 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between"
            >
              <div>
                <p className="font-medium">
                  {size.product_name} · {formatShoeSize(size.size)}
                </p>
                <p className="text-sm text-muted-foreground">
                  {size.sku} · {size.order_count} paid order(s)
                </p>
              </div>
              <p className="text-sm font-semibold tabular-nums">{size.sold_quantity} sold</p>
            </div>
          ))}
        </div>
        {report.sold_out_sizes.length === 0 ? (
          <p className="text-sm text-muted-foreground">No paid size sales in this range.</p>
        ) : null}
      </section>
        </>
      ) : null}
    </div>
  );
}

function ReportCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="border border-border bg-white p-6">
      <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">{label}</p>
      <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tabular-nums">
        {value}
      </p>
    </div>
  );
}
