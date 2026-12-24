"use client";

import Link from "next/link";
import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";

import { OrderStatusBadge } from "@/features/orders/components/order-status-badge";
import { orderStatusLabel } from "@/features/orders/status";

import { useAdminOrdersQuery } from "../hooks";
import { ADMIN_ORDER_STATUSES, parseAdminOrderFilters } from "../order-filters";

export function OrdersAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState("");
  const [orderNumberInput, setOrderNumberInput] = useState("");
  const [orderNumber, setOrderNumber] = useState("");
  const filters = parseAdminOrderFilters({ status, orderNumber });
  const ordersQuery = useAdminOrdersQuery(page, filters, Boolean(accessToken));

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Orders
        </h1>
      </FadeIn>

      <form
        className="grid gap-4 border border-border bg-white p-4 sm:grid-cols-[180px_1fr_auto]"
        onSubmit={(event) => {
          event.preventDefault();
          setPage(1);
          setOrderNumber(orderNumberInput);
        }}
      >
        <div className="space-y-2">
          <Label htmlFor="admin-order-status">Status</Label>
          <select
            id="admin-order-status"
            className="h-8 w-full rounded-lg border border-border bg-background px-2 text-sm"
            value={status}
            onChange={(event) => {
              setPage(1);
              setStatus(event.target.value);
            }}
          >
            <option value="">All statuses</option>
            {ADMIN_ORDER_STATUSES.map((item) => (
              <option key={item} value={item}>
                {orderStatusLabel(item)}
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-2">
          <Label htmlFor="admin-order-number">Order number</Label>
          <Input
            id="admin-order-number"
            value={orderNumberInput}
            onChange={(event) => setOrderNumberInput(event.target.value)}
            placeholder="Search order number"
          />
        </div>
        <div className="flex items-end">
          <Button type="submit">Search</Button>
        </div>
      </form>

      {ordersQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(ordersQuery.error)}</p>
      ) : null}
      {ordersQuery.data && ordersQuery.isFetching ? (
        <p className="text-sm text-muted-foreground" role="status">
          Refreshing order statuses…
        </p>
      ) : null}
      <div className="space-y-3">
        {ordersQuery.data?.items.map((order) => (
          <div
            key={order.order_number}
            className="flex flex-col gap-3 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between"
          >
            <div>
              <p className="font-medium">{order.order_number}</p>
              <p className="text-sm text-muted-foreground">
                {order.item_count} item(s) · {new Date(order.created_at).toLocaleString("id-ID")}
                {order.payment_type ? ` · ${order.payment_type}` : ""}
              </p>
              {order.tracking_number ? (
                <p className="text-sm text-muted-foreground">Tracking: {order.tracking_number}</p>
              ) : null}
              <p className="text-sm font-semibold tabular-nums">{formatIDR(order.total_amount)}</p>
            </div>
            <div className="flex items-center gap-2">
              <OrderStatusBadge status={order.status} />
              <Link
                href={`/admin/orders/${encodeURIComponent(order.order_number)}`}
                className={buttonVariants({ variant: "outline", size: "sm" })}
              >
                View detail
              </Link>
            </div>
          </div>
        ))}
      </div>
      {ordersQuery.data && ordersQuery.data.items.length === 0 ? (
        <p className="text-sm text-muted-foreground">No orders match the current filters.</p>
      ) : null}
      <PageControls
        page={ordersQuery.data?.meta?.page ?? page}
        totalPages={ordersQuery.data?.meta?.total_pages ?? 1}
        disabled={ordersQuery.isFetching}
        onPageChange={setPage}
      />
    </div>
  );
}
