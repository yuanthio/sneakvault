"use client";

import Link from "next/link";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";
import { useCartStore } from "@/features/cart";
import { payWithSnap } from "@/features/checkout";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import { orderKeys, useOrderDetailQuery } from "../hooks";

type OrderDetailPanelProps = {
  orderNumber: string;
};

export function OrderDetailPanel({ orderNumber }: OrderDetailPanelProps) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const clearCart = useCartStore((state) => state.clear);
  const queryClient = useQueryClient();
  const orderQuery = useOrderDetailQuery(orderNumber, Boolean(accessToken));
  const [payMessage, setPayMessage] = useState<string | null>(null);
  const [payError, setPayError] = useState<string | null>(null);
  const [paying, setPaying] = useState(false);

  const refreshOrders = () => {
    void orderQuery.refetch();
    void queryClient.invalidateQueries({ queryKey: orderKeys.list() });
  };

  const onContinuePay = async () => {
    const order = orderQuery.data;
    if (!order?.snap_token) {
      setPayError("Snap token is unavailable for this order.");
      return;
    }
    setPaying(true);
    setPayError(null);
    setPayMessage(null);
    try {
      await payWithSnap(order.snap_token, {
        onSuccess: () => {
          // Cart may still hold lines if checkout Snap was closed before clear; drop them once paid.
          clearCart();
          setPayMessage("Payment submitted. Status will sync via Midtrans webhook.");
          refreshOrders();
          window.setTimeout(() => refreshOrders(), 2500);
        },
        onPending: () => {
          clearCart();
          setPayMessage("Payment is still pending confirmation.");
          refreshOrders();
          window.setTimeout(() => refreshOrders(), 2500);
        },
        onError: () => {
          setPayError(
            "Midtrans reported a payment error. If Midtrans later shows settlement, wait for the webhook or use Resend notification.",
          );
          refreshOrders();
        },
        onClose: () => setPayMessage((current) => current ?? "Snap closed."),
      });
    } catch (error) {
      setPayError(getErrorMessage(error, "Unable to open Midtrans Snap"));
    } finally {
      setPaying(false);
    }
  };

  return (
    <FadeIn className="space-y-8">
      <div>
        <Link
          href="/account/orders"
          className="text-sm text-muted-foreground hover:text-foreground hover:underline underline-offset-4"
        >
          ← All orders
        </Link>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          {orderNumber}
        </h1>
      </div>

      {orderQuery.isLoading ? (
        <p className="text-sm text-muted-foreground">Loading order…</p>
      ) : null}
      {orderQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(orderQuery.error, "Unable to load order")}
        </p>
      ) : null}

      {orderQuery.data ? (
        <>
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">{orderQuery.data.status}</Badge>
            {orderQuery.data.payment_type ? (
              <Badge variant="outline">{orderQuery.data.payment_type}</Badge>
            ) : null}
            <p className="text-sm font-semibold tabular-nums">
              {formatIDR(orderQuery.data.total_amount)}
            </p>
          </div>

          <section className="space-y-3">
            <h2 className="font-[family-name:var(--font-display)] text-xl font-bold">Items</h2>
            <ul className="divide-y divide-border/70 rounded-xl border border-border/80">
              {orderQuery.data.items.map((item) => (
                <li
                  key={`${item.product_variant_id}-${item.size}`}
                  className="flex items-center justify-between gap-3 px-4 py-3 text-sm"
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

          <section className="space-y-2 rounded-xl border border-border/80 px-4 py-3 text-sm">
            <h2 className="font-medium text-foreground">Shipping</h2>
            <p className="text-muted-foreground">
              {orderQuery.data.shipping_address.recipient_name} ·{" "}
              {orderQuery.data.shipping_address.phone}
            </p>
            <p className="text-muted-foreground">
              {orderQuery.data.shipping_address.street_address},{" "}
              {orderQuery.data.shipping_address.city}{" "}
              {orderQuery.data.shipping_address.postal_code}
            </p>
          </section>

          {orderQuery.data.can_continue_pay ? (
            <Button type="button" size="lg" disabled={paying} onClick={() => void onContinuePay()}>
              {paying ? "Opening Snap…" : "Continue payment"}
            </Button>
          ) : null}

          {payError ? (
            <p className="text-sm text-destructive" role="alert">
              {payError}
            </p>
          ) : null}
          {payMessage ? (
            <p className="text-sm text-foreground" role="status">
              {payMessage}
            </p>
          ) : null}
        </>
      ) : null}
    </FadeIn>
  );
}
