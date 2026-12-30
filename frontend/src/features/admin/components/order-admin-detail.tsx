"use client";

import Link from "next/link";
import { useState } from "react";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import {
  OrderFulfillmentInfo,
  OrderMoneySummary,
  OrderStatusBadge,
  fulfillmentActionLabel,
  nextFulfillmentStatus,
} from "@/features/orders";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";

import { shipOrderConfirm } from "../confirm";
import { buildFulfillmentPayload } from "../fulfillment";
import { useAdminOrderQuery, useUpdateAdminOrderFulfillmentMutation } from "../hooks";
import { AdminPageSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";

type OrderAdminDetailProps = {
  orderNumber: string;
};

type FulfillmentPayload = {
  status: "PROCESSING" | "SHIPPED" | "DELIVERED";
  tracking_number?: string;
};

export function OrderAdminDetail({ orderNumber }: OrderAdminDetailProps) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const orderQuery = useAdminOrderQuery(orderNumber, Boolean(accessToken));
  const fulfillmentMutation = useUpdateAdminOrderFulfillmentMutation(orderNumber);
  const [trackingNumber, setTrackingNumber] = useState("");
  const [fulfillmentError, setFulfillmentError] = useState<string | null>(null);
  const [pendingShip, setPendingShip] = useState<FulfillmentPayload | null>(null);
  const order = orderQuery.data;
  const nextStatus = order ? nextFulfillmentStatus(order.status) : null;

  const submitFulfillment = async (payload: FulfillmentPayload) => {
    setFulfillmentError(null);
    try {
      await fulfillmentMutation.mutateAsync(payload);
      setTrackingNumber("");
      setPendingShip(null);
      toast.success(`Order marked as ${payload.status.toLowerCase()}.`);
    } catch (error) {
      toast.error(getErrorMessage(error, "Unable to update fulfillment"));
    }
  };

  const onAdvanceFulfillment = async () => {
    if (!order || !nextStatus) {
      setFulfillmentError("This order cannot advance fulfillment.");
      return;
    }
    const payload = buildFulfillmentPayload(order.status, trackingNumber);
    if ("error" in payload) {
      setFulfillmentError(payload.error);
      return;
    }
    setFulfillmentError(null);
    if (payload.status === "SHIPPED") {
      setPendingShip(payload);
      return;
    }
    await submitFulfillment(payload);
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <Link
          href="/admin/orders"
          className="text-sm text-muted-foreground hover:text-foreground hover:underline underline-offset-4"
        >
          ← All orders
        </Link>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
          {orderNumber}
        </h1>
      </FadeIn>

      {orderQuery.isLoading ? <AdminPageSkeleton /> : null}
      {orderQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(orderQuery.error, "Unable to load order")}</p>
      ) : null}

      {order ? (
        <>
          <div className="flex flex-wrap items-center gap-2">
            <OrderStatusBadge status={order.status} />
            {order.payment_type ? <Badge variant="outline">{order.payment_type}</Badge> : null}
            <p className="text-sm font-semibold tabular-nums">{formatIDR(order.total_amount)}</p>
          </div>
          <OrderMoneySummary
            items_subtotal={order.items_subtotal}
            shipping_fee={order.shipping_fee}
            discount_amount={order.discount_amount}
            coupon_code={order.coupon_code}
            total_amount={order.total_amount}
            city={order.shipping_address.city}
            className="space-y-2 border border-border bg-white p-6 text-sm"
          />
          {order.status === "PENDING" && orderQuery.isFetching ? (
            <p className="text-sm text-muted-foreground" role="status">
              Checking the latest payment status…
            </p>
          ) : null}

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

          <OrderFulfillmentInfo
            status={order.status}
            trackingNumber={order.tracking_number}
            shippedAt={order.shipped_at}
            className="space-y-2 border border-border bg-white p-6 text-sm"
          />

          <section className="space-y-4 border border-border bg-white p-6">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Fulfillment</h2>
            {nextStatus ? (
              <>
                <p className="text-sm text-muted-foreground">
                  Advance this paid order one step at a time. Tracking is required before shipping.
                </p>
                {nextStatus === "SHIPPED" ? (
                  <div className="max-w-md space-y-2">
                    <Label htmlFor="tracking-number">Tracking number</Label>
                    <Input
                      id="tracking-number"
                      value={trackingNumber}
                      onChange={(event) => {
                        setTrackingNumber(event.target.value);
                        setFulfillmentError(null);
                      }}
                      placeholder="Courier tracking number"
                      autoComplete="off"
                      maxLength={64}
                      disabled={pendingShip !== null || fulfillmentMutation.isPending}
                    />
                    {fulfillmentError ? (
                      <p className="text-sm text-destructive" role="alert">
                        {fulfillmentError}
                      </p>
                    ) : null}
                  </div>
                ) : null}
                <Button
                  type="button"
                  disabled={
                    fulfillmentMutation.isPending ||
                    (nextStatus === "SHIPPED" && trackingNumber.trim() === "")
                  }
                  onClick={() => void onAdvanceFulfillment()}
                >
                  {fulfillmentMutation.isPending ? "Updating…" : fulfillmentActionLabel(nextStatus)}
                </Button>
                {nextStatus !== "SHIPPED" && fulfillmentError ? (
                  <p className="text-sm text-destructive" role="alert">
                    {fulfillmentError}
                  </p>
                ) : null}
              </>
            ) : (
              <p className="text-sm text-muted-foreground">
                Fulfillment starts after payment and stops at delivered. Pending, cancelled, expired,
                and failed orders cannot be advanced here.
              </p>
            )}
          </section>
        </>
      ) : null}

      <ConfirmActionDialog
        open={pendingShip !== null}
        copy={
          pendingShip?.tracking_number
            ? shipOrderConfirm(orderNumber, pendingShip.tracking_number)
            : null
        }
        pending={fulfillmentMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingShip(null);
          }
        }}
        onConfirm={() => {
          if (!pendingShip || pendingShip.status !== "SHIPPED" || !pendingShip.tracking_number) {
            return;
          }
          void submitFulfillment(pendingShip);
        }}
      />
    </div>
  );
}
