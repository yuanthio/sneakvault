"use client";

import { useQueryClient } from "@tanstack/react-query";
import Image from "next/image";
import Link from "next/link";
import { useEffect, useRef, useState, useTransition } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { CheckoutAddressSection } from "@/features/auth";
import { useCartStore, validateCartAgainstCatalog } from "@/features/cart";
import { refreshNotificationsAfterPayment } from "@/features/notification";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";
import { resolveProductImageSrc } from "@/lib/product-image";

import { useCheckoutMutation } from "../hooks";
import { payWithSnap } from "../lib/midtrans-snap";

export function CheckoutView() {
  const items = useCartStore((state) => state.items);
  const replaceItems = useCartStore((state) => state.replaceItems);
  const clearCart = useCartStore((state) => state.clear);
  const subtotal = useCartStore((state) => state.subtotal);
  const [addressId, setAddressId] = useState<string | null>(null);
  const [stockNotice, setStockNotice] = useState<string | null>(null);
  const [payMessage, setPayMessage] = useState<string | null>(null);
  const [payError, setPayError] = useState<string | null>(null);
  const [hydrated, setHydrated] = useState(() => useCartStore.persist.hasHydrated());
  const [validating, startValidate] = useTransition();
  const validatedRef = useRef(false);
  const checkoutMutation = useCheckoutMutation();
  const queryClient = useQueryClient();

  useEffect(() => {
    const unsub = useCartStore.persist.onFinishHydration(() => setHydrated(true));
    setHydrated(useCartStore.persist.hasHydrated());
    return unsub;
  }, []);

  // Wait for Zustand persist rehydration so we do not skip stock checks on an empty initial state.
  useEffect(() => {
    if (!hydrated || validatedRef.current || items.length === 0) {
      return;
    }
    validatedRef.current = true;
    let cancelled = false;
    const snapshot = items;
    startValidate(async () => {
      const result = await validateCartAgainstCatalog(snapshot);
      if (cancelled) {
        return;
      }
      replaceItems(result.items);
      if (result.removedCount > 0 || result.adjustedCount > 0) {
        setStockNotice(
          result.removedCount > 0
            ? "Some cart lines were removed because stock changed."
            : "Quantities were adjusted to match current stock.",
        );
      }
    });
    return () => {
      cancelled = true;
    };
  }, [hydrated, items, replaceItems]);

  const onPay = async () => {
    setPayError(null);
    setPayMessage(null);

    if (!addressId) {
      setPayError("Select a shipping address before paying.");
      return;
    }
    if (items.length === 0) {
      setPayError("Your cart is empty.");
      return;
    }

    try {
      const validated = await validateCartAgainstCatalog(items);
      replaceItems(validated.items);
      if (validated.items.length === 0) {
        setPayError("No sellable items remain in the cart.");
        return;
      }

      const result = await checkoutMutation.mutateAsync({
        address_id: addressId,
        items: validated.items.map((item) => ({
          product_variant_id: item.product_variant_id,
          quantity: item.quantity,
        })),
      });

      // Order + stock reservation already exist server-side — clear cart even if Snap is closed/retried from /account/orders.
      clearCart();

      await payWithSnap(result.snap_token, {
        onSuccess: () => {
          setPayMessage(`Payment submitted for ${result.order_number}. Status will update via Midtrans.`);
          refreshNotificationsAfterPayment(queryClient);
        },
        onPending: () => {
          setPayMessage(`Order ${result.order_number} is pending payment confirmation.`);
        },
        onError: () => {
          setPayError("Midtrans reported a payment error. Continue from Orders if the charge is still open.");
        },
        onClose: () => {
          setPayMessage(
            (current) =>
              current ??
              `Snap closed. Order ${result.order_number} stays PENDING — pay again from Account → Orders.`,
          );
        },
      });
    } catch (error) {
      setPayError(getErrorMessage(error, "Checkout failed"));
    }
  };

  const busy = checkoutMutation.isPending || validating;

  return (
    <FadeIn className="space-y-10">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Checkout
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Review & pay
        </h1>
        <p className="mt-2 max-w-lg text-sm text-muted-foreground">
          Confirm shipping, review your size selections, then open Midtrans Snap Sandbox. Final totals
          are calculated on the server.
        </p>
      </div>

      <section className="space-y-4">
        <h2 className="font-[family-name:var(--font-display)] text-xl font-bold">Order summary</h2>
        {validating ? (
          <p className="text-xs text-muted-foreground">Re-checking variant stock…</p>
        ) : null}
        {stockNotice ? (
          <p className="text-xs text-muted-foreground" role="status">
            {stockNotice}
          </p>
        ) : null}

        {items.length === 0 ? (
          <div className="rounded-xl border border-border/80 px-4 py-6 text-sm text-muted-foreground">
            Cart is empty.{" "}
            <Link href="/" className="text-foreground underline underline-offset-4">
              Browse the catalog
            </Link>
            .
          </div>
        ) : (
          <ul className="divide-y divide-border/70 rounded-xl border border-border/80">
            {items.map((item) => (
              <li
                key={`${item.product_id}:${item.product_variant_id}`}
                className="flex gap-3 px-4 py-3"
              >
                <div className="relative h-16 w-16 shrink-0 overflow-hidden rounded-md bg-muted">
                  {item.image_url ? (
                    <Image
                      src={resolveProductImageSrc(item.image_url)}
                      alt={item.product_name}
                      fill
                      className="object-cover"
                      sizes="64px"
                    />
                  ) : null}
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{item.product_name}</p>
                  <p className="text-xs text-muted-foreground">
                    {formatShoeSize(item.size)} · qty {item.quantity}
                  </p>
                </div>
                <p className="text-sm font-semibold tabular-nums">
                  {formatIDR(item.unit_price * item.quantity)}
                </p>
              </li>
            ))}
          </ul>
        )}

        <div className="flex items-center justify-between gap-3">
          <p className="text-sm text-muted-foreground">Estimated subtotal</p>
          <p className="font-[family-name:var(--font-display)] text-2xl font-bold tabular-nums">
            {formatIDR(subtotal())}
          </p>
        </div>
      </section>

      <CheckoutAddressSection
        selectedId={addressId}
        onSelect={(address) => setAddressId(address.id)}
        showHeading
      />

      <div className="flex flex-wrap gap-3">
        <Link
          href="/account/addresses"
          className="inline-flex h-8 items-center justify-center rounded-lg border border-border bg-background px-2.5 text-sm font-medium hover:bg-muted"
        >
          Manage addresses
        </Link>
        <Button
          type="button"
          size="lg"
          disabled={busy || items.length === 0 || !addressId}
          onClick={() => {
            void onPay();
          }}
        >
          {checkoutMutation.isPending ? "Creating order…" : "Pay with Midtrans"}
        </Button>
      </div>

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
    </FadeIn>
  );
}
