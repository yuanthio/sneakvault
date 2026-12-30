"use client";

import Link from "next/link";
import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { buttonVariants } from "@/components/ui/button";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";

import { useOrdersQuery } from "../hooks";
import { OrderPreviewPhotos } from "./order-preview-photos";
import { OrderStatusBadge } from "./order-status-badge";

export function OrdersPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const [page, setPage] = useState(1);
  const ordersQuery = useOrdersQuery(page, Boolean(accessToken));
  const orders = ordersQuery.data?.items ?? [];

  return (
    <FadeIn className="space-y-8">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Account
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
          Orders
        </h1>
        <p className="mt-2 max-w-lg text-sm text-muted-foreground">
          Track payment and fulfillment status. Opening this page refreshes pending payments.
        </p>
      </div>

      {ordersQuery.isLoading ? (
        <p className="text-sm text-muted-foreground">Loading orders…</p>
      ) : null}
      {ordersQuery.data &&
      ordersQuery.isFetching &&
      orders.some((order) => order.status === "PENDING") ? (
        <p className="text-sm text-muted-foreground" role="status">
          Checking the latest payment status…
        </p>
      ) : null}
      {ordersQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(ordersQuery.error, "Unable to load orders")}
        </p>
      ) : null}

      {ordersQuery.data && orders.length === 0 ? (
        <div className="rounded-xl border border-border/80 px-4 py-8 text-sm text-muted-foreground">
          No orders yet.{" "}
          <Link href="/catalog" className="text-foreground underline underline-offset-4">
            Browse the catalog
          </Link>
          .
        </div>
      ) : null}

      {orders.length > 0 ? (
        <ul className="divide-y divide-border/70 rounded-xl border border-border/80">
          {orders.map((order) => (
            <li
              key={order.order_number}
              className="flex flex-col gap-3 px-4 py-4 sm:flex-row sm:items-center sm:justify-between"
            >
              <div className="flex min-w-0 items-start gap-3">
                <OrderPreviewPhotos images={order.preview_images} orderNumber={order.order_number} />
                <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <p className="font-medium text-foreground">{order.order_number}</p>
                  <OrderStatusBadge status={order.status} />
                </div>
                <p className="text-xs text-muted-foreground">
                  {order.item_count} item(s) · {new Date(order.created_at).toLocaleString("id-ID")}
                </p>
                {order.tracking_number ? (
                  <p className="text-xs text-muted-foreground">Tracking: {order.tracking_number}</p>
                ) : null}
                {order.shipped_at ? (
                  <p className="text-xs text-muted-foreground">
                    Shipped {new Date(order.shipped_at).toLocaleString("id-ID")}
                  </p>
                ) : null}
                <p className="text-sm font-semibold tabular-nums">{formatIDR(order.total_amount)}</p>
                </div>
              </div>
              <Link
                href={`/account/orders/${encodeURIComponent(order.order_number)}`}
                className={buttonVariants({ variant: "outline", size: "sm" })}
              >
                View detail
              </Link>
            </li>
          ))}
        </ul>
      ) : null}
      <PageControls
        page={ordersQuery.data?.meta?.page ?? page}
        totalPages={ordersQuery.data?.meta?.total_pages ?? 1}
        disabled={ordersQuery.isFetching}
        onPageChange={setPage}
      />
    </FadeIn>
  );
}
