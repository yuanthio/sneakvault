"use client";

import Link from "next/link";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import { useAdminOrderQuery } from "../hooks";

type OrderAdminDetailProps = {
  orderNumber: string;
};

export function OrderAdminDetail({ orderNumber }: OrderAdminDetailProps) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const orderQuery = useAdminOrderQuery(orderNumber, Boolean(accessToken));
  const order = orderQuery.data;

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <Link
          href="/admin/orders"
          className="text-sm text-muted-foreground hover:text-foreground hover:underline underline-offset-4"
        >
          ← All orders
        </Link>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          {orderNumber}
        </h1>
      </FadeIn>

      {orderQuery.isLoading ? <p className="text-sm text-muted-foreground">Loading order…</p> : null}
      {orderQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(orderQuery.error, "Unable to load order")}</p>
      ) : null}

      {order ? (
        <>
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">{order.status}</Badge>
            {order.payment_type ? <Badge variant="outline">{order.payment_type}</Badge> : null}
            <p className="text-sm font-semibold tabular-nums">{formatIDR(order.total_amount)}</p>
          </div>

          <section className="space-y-3 border border-border bg-white p-6">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Items</h2>
            <ul className="divide-y divide-border/70">
              {order.items.map((item) => (
                <li
                  key={`${item.product_variant_id}-${item.size}`}
                  className="flex items-center justify-between gap-3 py-3 text-sm"
                >
                  <div>
                    <p className="font-medium">{item.product_name}</p>
                    <p className="text-xs text-muted-foreground">
                      {formatShoeSize(item.size)} · qty {item.quantity}
                    </p>
                  </div>
                  <p className="font-semibold tabular-nums">{formatIDR(item.subtotal)}</p>
                </li>
              ))}
            </ul>
          </section>

          <section className="space-y-2 border border-border bg-white p-6 text-sm">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Shipping</h2>
            <p className="text-muted-foreground">
              {order.shipping_address.recipient_name} · {order.shipping_address.phone}
            </p>
            <p className="text-muted-foreground">
              {order.shipping_address.street_address}, {order.shipping_address.city}{" "}
              {order.shipping_address.postal_code}
            </p>
          </section>

          <section className="space-y-2 border border-border bg-white p-6 text-sm">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Payment</h2>
            <p className="text-muted-foreground">Status: {order.status}</p>
            <p className="text-muted-foreground">
              Method: {order.payment_type || "Not recorded yet"}
            </p>
            <p className="text-muted-foreground">
              Paid at: {order.paid_at ? new Date(order.paid_at).toLocaleString("id-ID") : "—"}
            </p>
          </section>
        </>
      ) : null}
    </div>
  );
}
