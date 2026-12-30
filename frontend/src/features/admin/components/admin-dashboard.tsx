"use client";

import Link from "next/link";
import { useEffect, useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import {
  currentMonthReportRange,
  dashboardOrderTotal,
  orderStatusChartRows,
} from "../dashboard";
import { useAdminDashboardQuery, useAdminReportQuery } from "../hooks";
import { productDetailPath } from "../list-media";
import { reportRevenueMatches, type ReportDateRange } from "../reports";
import { lowStockLabel } from "../stock";
import { AdminDashboardSkeleton } from "./admin-list-skeleton";
import { LowStockChart } from "./low-stock-chart";
import { OrderStatusChart } from "./order-status-chart";

export function AdminDashboard() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const isAdmin = Boolean(accessToken) && user?.role === "admin";
  const dashboardQuery = useAdminDashboardQuery(isAdmin);
  const [monthRange, setMonthRange] = useState<ReportDateRange | null>(null);
  const reportQuery = useAdminReportQuery(monthRange, isAdmin);
  const dashboard = dashboardQuery.data;
  const report = reportQuery.data;
  const statusRows = orderStatusChartRows(dashboard?.orders_by_status);
  const orderTotal = dashboard ? dashboardOrderTotal(statusRows) : null;
  const moneyMatches = report ? reportRevenueMatches(report) : false;

  useEffect(() => {
    // Default dates are computed after mount so SSR HTML does not depend on the current clock.
    setMonthRange(currentMonthReportRange());
  }, []);

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">Store</p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
          Overview
        </h1>
        <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
          Product count, all-time order status, current low stock, and this month&apos;s paid revenue.
        </p>
      </FadeIn>

      {dashboardQuery.isLoading || monthRange === null ? <AdminDashboardSkeleton /> : null}
      {dashboardQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(dashboardQuery.error)}</p>
      ) : null}

      {dashboard && monthRange ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <SummaryCard label="Products" value={String(dashboard.product_count)} />
            <SummaryCard label="Orders" value={String(orderTotal ?? 0)} />
            <SummaryCard label="Low stock" value={String(dashboard.low_stock.length)} />
            <div className="border border-border bg-white p-6">
              <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">
                This month revenue
              </p>
              {reportQuery.isError ? (
                <p className="mt-2 text-sm text-destructive">{getErrorMessage(reportQuery.error)}</p>
              ) : null}
              {!report && !reportQuery.isError ? (
                <p className="mt-2 text-sm text-muted-foreground">Loading this month&apos;s report…</p>
              ) : null}
              {report ? (
                <>
                  <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tabular-nums">
                    {formatIDR(report.revenue)}
                  </p>
                  <p className="mt-2 text-xs text-muted-foreground">
                    {report.start_date} to {report.end_date} · WIB
                  </p>
                  {!moneyMatches ? (
                    <p className="mt-2 text-sm text-destructive">
                      Revenue does not match subtotal, discount, and shipping.
                    </p>
                  ) : null}
                  <Link
                    href="/admin/reports"
                    className={`${buttonVariants({ variant: "outline", size: "sm" })} mt-4`}
                  >
                    Open reports
                  </Link>
                </>
              ) : null}
            </div>
          </div>

          {report && moneyMatches ? (
            <p className="text-sm text-muted-foreground">
              This month revenue uses the same paid-order report as Reports: {formatIDR(report.items_subtotal)}{" "}
              subtotal minus {formatIDR(report.discount_amount)} discount plus{" "}
              {formatIDR(report.shipping_fee)} shipping. Pending, cancelled, expired, and failed orders
              are excluded.
            </p>
          ) : null}

          <OrderStatusChart rows={statusRows} />

          <section className="space-y-3">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">
              Low stock variants
            </h2>
            <p className="text-sm text-muted-foreground">
              Current size stock at or below 3 pairs. This is inventory now, not historical sales.
            </p>
            {dashboard.low_stock.length === 0 ? (
              <p className="text-sm text-muted-foreground">No size variants are at or below 3 pairs.</p>
            ) : (
              <>
                <LowStockChart variants={dashboard.low_stock} />
                <div className="space-y-3">
                  {dashboard.low_stock.map((variant) => {
                    const detailPath = productDetailPath(variant.product_id);
                    return (
                      <div
                        key={variant.variant_id}
                        className="flex flex-col gap-3 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between"
                      >
                        <div>
                          <p className="font-medium">{variant.product_name}</p>
                          <p className="text-sm text-muted-foreground">
                            {formatShoeSize(variant.size)} · {variant.sku} · stock {variant.stock}
                          </p>
                        </div>
                        <div className="flex items-center gap-2">
                          <Badge variant={variant.stock <= 0 ? "destructive" : "secondary"}>
                            {lowStockLabel(variant.stock)}
                          </Badge>
                          {detailPath ? (
                            <Link
                              href={detailPath}
                              className={buttonVariants({ variant: "outline", size: "sm" })}
                            >
                              Manage product
                            </Link>
                          ) : null}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </>
            )}
          </section>
        </>
      ) : null}
    </div>
  );
}

function SummaryCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="border border-border bg-white p-6">
      <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">{label}</p>
      <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tabular-nums">
        {value}
      </p>
    </div>
  );
}
