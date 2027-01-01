"use client";

import Link from "next/link";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";
import { useCartStore } from "@/features/cart";
import { payWithSnap } from "@/features/checkout";
import { notificationKeys, refreshNotificationsAfterPayment } from "@/features/notification";
import { OrderReviewSection } from "@/features/review";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import { orderKeys, useCancelOrderMutation, useOrderDetailQuery } from "../hooks";
import {
  canMemberCancelOrder,
  canMemberContinuePay,
  closedUnpaidOrderNotice,
  isPendingPaymentRefresh,
  memberOrderActions,
  memberOrderEmailNotice,
  paymentStatusSyncMessage,
} from "../status";
import { OrderFulfillmentInfo } from "./order-fulfillment-info";
import { OrderMoneySummary } from "./order-money-summary";
import { OrderReturnPanel } from "./order-return-panel";
import { OrderStatusBadge } from "./order-status-badge";

type OrderDetailPanelProps = {
  orderNumber: string;
};

export function OrderDetailPanel({ orderNumber }: OrderDetailPanelProps) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const clearCart = useCartStore((state) => state.clear);
  const queryClient = useQueryClient();
  const orderQuery = useOrderDetailQuery(orderNumber, Boolean(accessToken));
  const cancelMutation = useCancelOrderMutation(orderNumber);
  const [payMessage, setPayMessage] = useState<string | null>(null);
  const [payError, setPayError] = useState<string | null>(null);
  const [paying, setPaying] = useState(false);
  const [confirmCancel, setConfirmCancel] = useState(false);
  const [cancelError, setCancelError] = useState<string | null>(null);
  const [cancelMessage, setCancelMessage] = useState<string | null>(null);

  const refreshOrders = () => {
    void orderQuery.refetch();
    void queryClient.invalidateQueries({ queryKey: orderKeys.all });
    void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
  };

  const busy = paying || cancelMutation.isPending;
  const waitingForLatestStatus = orderQuery.data
    ? isPendingPaymentRefresh(orderQuery.data.status, orderQuery.isFetching)
    : false;
  const orderActions = orderQuery.data
    ? memberOrderActions(orderQuery.data, { isFetching: orderQuery.isFetching })
    : null;
  const closedNotice = orderQuery.data ? closedUnpaidOrderNotice(orderQuery.data.status) : null;
  const emailNotice = orderQuery.data
    ? memberOrderEmailNotice(orderQuery.data.status, orderQuery.data.email_confirmation?.state)
    : null;
  const pendingEmailRefreshKey = useRef<string | null>(null);
  const refetchOrder = orderQuery.refetch;

  useEffect(() => {
    const status = orderQuery.data?.status;
    const confirmationState = orderQuery.data?.email_confirmation?.state;
    if (!status || confirmationState !== "pending") {
      return;
    }
    const refreshKey = `${orderNumber}:${status}`;
    if (pendingEmailRefreshKey.current === refreshKey) {
      return;
    }
    // GET starts an async retry. One follow-up read shows the send result without polling.
    const timer = window.setTimeout(() => {
      pendingEmailRefreshKey.current = refreshKey;
      void refetchOrder();
    }, 2500);
    return () => window.clearTimeout(timer);
  }, [
    orderNumber,
    refetchOrder,
    orderQuery.data?.email_confirmation?.state,
    orderQuery.data?.status,
  ]);

  const onContinuePay = async () => {
    const order = orderQuery.data;
    if (confirmCancel || waitingForLatestStatus) {
      return;
    }
    if (!order || !canMemberContinuePay(order) || !order.snap_token) {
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
          setPayMessage("Payment submitted. Checking the latest payment status.");
          refreshOrders();
          window.setTimeout(() => refreshOrders(), 2500);
          refreshNotificationsAfterPayment(queryClient);
        },
        onPending: () => {
          clearCart();
          setPayMessage("Payment is still pending confirmation.");
          refreshOrders();
          window.setTimeout(() => refreshOrders(), 2500);
        },
        onError: () => {
          setPayError(
            "Midtrans reported a payment error. Reload this page to check the latest payment status.",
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

  const onConfirmCancel = async () => {
    const order = orderQuery.data;
    if (waitingForLatestStatus) {
      return;
    }
    if (!order || !canMemberCancelOrder(order)) {
      setCancelError("Only pending orders can be cancelled.");
      setConfirmCancel(false);
      return;
    }
    setCancelError(null);
    setCancelMessage(null);
    try {
      await cancelMutation.mutateAsync();
      setConfirmCancel(false);
      setCancelMessage("Order cancelled. Reserved size stock has been restored.");
    } catch (error) {
      setCancelError(getErrorMessage(error, "Unable to cancel this order"));
      setConfirmCancel(false);
      // Webhook may have already moved the order off PENDING; refresh so stale actions disappear.
      refreshOrders();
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
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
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
            <OrderStatusBadge status={orderQuery.data.status} />
            {orderQuery.data.payment_type ? (
              <Badge variant="outline">{orderQuery.data.payment_type}</Badge>
            ) : null}
            <p className="text-sm font-semibold tabular-nums">
              {formatIDR(orderQuery.data.total_amount)}
            </p>
          </div>
          <OrderMoneySummary
            items_subtotal={orderQuery.data.items_subtotal}
            shipping_fee={orderQuery.data.shipping_fee}
            discount_amount={orderQuery.data.discount_amount}
            coupon_code={orderQuery.data.coupon_code}
            total_amount={orderQuery.data.total_amount}
            city={orderQuery.data.shipping_address.city}
            className="space-y-2 rounded-xl border border-border/80 px-4 py-3 text-sm"
          />
          {waitingForLatestStatus ? (
            <p className="text-sm text-muted-foreground" role="status">
              Checking the latest payment status…
            </p>
          ) : null}
          {closedNotice ? (
            <p className="text-sm text-muted-foreground">{closedNotice}</p>
          ) : null}
          {emailNotice ? (
            <p className="text-sm text-muted-foreground">{emailNotice}</p>
          ) : null}

          <section className="space-y-3">
            <h2 className="font-[family-name:var(--font-display)] text-xl font-bold">Items</h2>
            <ul className="divide-y divide-border/70 rounded-xl border border-border/80">
              {orderQuery.data.items.map((item) => (
                <li
                  key={item.id || `${item.product_variant_id}-${item.size}`}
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

          <OrderFulfillmentInfo
            status={orderQuery.data.status}
            trackingNumber={orderQuery.data.tracking_number}
            shippedAt={orderQuery.data.shipped_at}
          />

          {orderQuery.data.status === "DELIVERED" ? (
            <OrderReturnPanel
              orderNumber={orderQuery.data.order_number}
              deliveredAt={orderQuery.data.delivered_at}
              items={orderQuery.data.items}
            />
          ) : null}

          {orderQuery.data.status === "DELIVERED" ? (
            <OrderReviewSection orderNumber={orderQuery.data.order_number} items={orderQuery.data.items} />
          ) : null}

          <div className="flex flex-wrap gap-3">
            {orderActions?.canContinuePay && !confirmCancel ? (
              <Button type="button" size="lg" disabled={busy} onClick={() => void onContinuePay()}>
                {paying ? "Opening Snap…" : "Continue payment"}
              </Button>
            ) : null}

            {orderActions?.canCancel && !confirmCancel ? (
              <Button
                type="button"
                size="lg"
                variant="outline"
                disabled={busy}
                onClick={() => {
                  setCancelError(null);
                  setConfirmCancel(true);
                }}
              >
                Cancel order
              </Button>
            ) : null}
          </div>

          {orderActions?.canCancel && confirmCancel ? (
            <div className="space-y-3 rounded-xl border border-border/80 px-4 py-4" role="alertdialog" aria-labelledby="cancel-order-title">
              <p id="cancel-order-title" className="text-sm font-medium">
                Cancel this pending order?
              </p>
              <p className="text-sm text-muted-foreground">
                Reserved size stock will be restored. Paid orders cannot be cancelled here.
              </p>
              <div className="flex flex-wrap gap-2">
                <Button type="button" variant="destructive" disabled={busy} onClick={() => void onConfirmCancel()}>
                  {cancelMutation.isPending ? "Cancelling…" : "Yes, cancel order"}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={busy}
                  onClick={() => setConfirmCancel(false)}
                >
                  Keep order
                </Button>
              </div>
            </div>
          ) : null}

          {payError ? (
            <p className="text-sm text-destructive" role="alert">
              {payError}
            </p>
          ) : null}
          {payMessage ? (
            <p className="text-sm text-foreground" role="status">
              {orderQuery.data.status === "PENDING"
                ? payMessage
                : paymentStatusSyncMessage(orderQuery.data.status)}
            </p>
          ) : null}
          {cancelError ? (
            <p className="text-sm text-destructive" role="alert">
              {cancelError}
            </p>
          ) : null}
          {cancelMessage ? (
            <p className="text-sm text-foreground" role="status">
              {cancelMessage}
            </p>
          ) : null}
        </>
      ) : null}
    </FadeIn>
  );
}
