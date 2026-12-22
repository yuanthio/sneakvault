"use client";

import Link from "next/link";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatShoeSize } from "@/lib/format";

import { useAdminDashboardQuery } from "../hooks";
import { orderStatusLabel } from "@/features/orders/status";

import { ADMIN_ORDER_STATUSES } from "../order-filters";
import { lowStockLabel } from "../stock";

export function AdminDashboard() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const dashboardQuery = useAdminDashboardQuery(Boolean(accessToken));
  const dashboard = dashboardQuery.data;
  const orderTotal = dashboard
    ? Object.values(dashboard.orders_by_status).reduce((sum, count) => sum + count, 0)
    : null;

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">Store</p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Overview
        </h1>
        <p className="mt-2 max-w-xl text-sm text-muted-foreground">
          Product count, order status, and size variants at or below 3 pairs.
        </p>
      </FadeIn>

      {dashboardQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(dashboardQuery.error)}</p>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div className="border border-border bg-white p-6">
          <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">Products</p>
          <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold">
            {dashboard?.product_count ?? "—"}
          </p>
        </div>
        <div className="border border-border bg-white p-6">
          <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">Orders</p>
          <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold">
            {orderTotal ?? "—"}
          </p>
        </div>
        <div className="border border-border bg-white p-6">
          <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">Low stock</p>
          <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold">
            {dashboard?.low_stock.length ?? "—"}
          </p>
        </div>
      </div>

      <section className="space-y-3">
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Orders by status</h2>
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {ADMIN_ORDER_STATUSES.map((status) => (
            <div key={status} className="border border-border bg-white p-4">
              <p className="text-xs uppercase tracking-[0.16em] text-muted-foreground">
                {orderStatusLabel(status)}
              </p>
              <p className="mt-2 font-[family-name:var(--font-display)] text-2xl font-bold">
                {dashboard?.orders_by_status[status] ?? "—"}
              </p>
            </div>
          ))}
        </div>
      </section>

      <section className="space-y-3">
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Low stock variants</h2>
        {dashboard && dashboard.low_stock.length === 0 ? (
          <p className="text-sm text-muted-foreground">No size variants are at or below 3 pairs.</p>
        ) : null}
        <div className="space-y-3">
          {dashboard?.low_stock.map((variant) => (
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
                <Link
                  href={`/admin/products/${variant.product_id}`}
                  className={buttonVariants({ variant: "outline", size: "sm" })}
                >
                  Manage product
                </Link>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
