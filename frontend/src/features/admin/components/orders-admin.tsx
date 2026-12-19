"use client";

import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";

import { useAdminOrdersQuery } from "../hooks";
import { AdminNav } from "./admin-nav";

export function OrdersAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const [page, setPage] = useState(1);
  const ordersQuery = useAdminOrdersQuery(page, Boolean(accessToken));

  return (
    <main className="mx-auto w-full max-w-6xl space-y-8 px-6 py-12 sm:px-10">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Orders
        </h1>
      </FadeIn>
      <AdminNav />
      {ordersQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(ordersQuery.error)}</p>
      ) : null}
      <div className="space-y-3">
        {ordersQuery.data?.items.map((order) => (
          <div key={order.order_number} className="flex flex-col gap-3 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <p className="font-medium">{order.order_number}</p>
              <p className="text-sm text-muted-foreground">
                {order.item_count} item(s) · {new Date(order.created_at).toLocaleString("id-ID")}
                {order.payment_type ? ` · ${order.payment_type}` : ""}
              </p>
              <p className="text-sm font-semibold tabular-nums">{formatIDR(order.total_amount)}</p>
            </div>
            <Badge variant="secondary">{order.status}</Badge>
          </div>
        ))}
      </div>
      <PageControls
        page={ordersQuery.data?.meta?.page ?? page}
        totalPages={ordersQuery.data?.meta?.total_pages ?? 1}
        disabled={ordersQuery.isFetching}
        onPageChange={setPage}
      />
    </main>
  );
}
