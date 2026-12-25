"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import Image from "next/image";
import Link from "next/link";
import { useEffect, useMemo, useRef, useState, useTransition } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import {
  addressKeys,
  CheckoutAddressSection,
  listAddresses,
  useAuthStore,
} from "@/features/auth";
import { useCartStore, validateCartAgainstCatalog } from "@/features/cart";
import { refreshNotificationsAfterPayment } from "@/features/notification";
import { OrderMoneySummary } from "@/features/orders/components/order-money-summary";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR, formatShoeSize } from "@/lib/format";
import { resolveProductImageSrc } from "@/lib/product-image";

import { quoteCheckout } from "../api";
import { checkoutKeys, useCheckoutMutation, useCheckoutQuoteQuery } from "../hooks";
import { payWithSnap } from "../lib/midtrans-snap";
import {
  checkoutItemsPayload,
  checkoutMoneyMatches,
  checkoutQuoteFingerprint,
  isCheckoutQuoteReady,
} from "../quote";

export function CheckoutView() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const items = useCartStore((state) => state.items);
  const replaceItems = useCartStore((state) => state.replaceItems);
  const clearCart = useCartStore((state) => state.clear);
  const [addressId, setAddressId] = useState<string | null>(null);
  const [stockNotice, setStockNotice] = useState<string | null>(null);
  const [payMessage, setPayMessage] = useState<string | null>(null);
  const [payError, setPayError] = useState<string | null>(null);
  const [paying, setPaying] = useState(false);
  const [hydrated, setHydrated] = useState(() => useCartStore.persist.hasHydrated());
  const [validating, startValidate] = useTransition();
  const validatedRef = useRef(false);
  const checkoutMutation = useCheckoutMutation();
  const queryClient = useQueryClient();
  const quoteItems = useMemo(() => checkoutItemsPayload(items), [items]);
  // Keep checkout addresses fresh so a city edit on the same address invalidates the quote.
  const addressesQuery = useQuery({
    queryKey: addressKeys.all,
    queryFn: listAddresses,
    enabled: Boolean(accessToken),
    staleTime: 0,
    refetchOnWindowFocus: true,
  });
  const selectedAddress = addressesQuery.data?.find((address) => address.id === addressId) ?? null;
  const quoteQuery = useCheckoutQuoteQuery(
    selectedAddress,
    quoteItems,
    Boolean(accessToken) && hydrated && !validating,
  );

  useEffect(() => {
    const unsub = useCartStore.persist.onFinishHydration(() => setHydrated(true));
    setHydrated(useCartStore.persist.hasHydrated());
    return unsub;
  }, []);

  useEffect(() => {
    if (!addressId || !addressesQuery.data) {
      return;
    }
    if (!addressesQuery.data.some((address) => address.id === addressId)) {
      setAddressId(null);
    }
  }, [addressId, addressesQuery.data]);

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

  const quotedLineByVariant = useMemo(() => {
    const lines = new Map<string, { unit_price: number; subtotal: number }>();
    for (const line of quoteQuery.data?.items ?? []) {
      lines.set(line.product_variant_id, {
        unit_price: line.unit_price,
        subtotal: line.subtotal,
      });
    }
    return lines;
  }, [quoteQuery.data]);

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
    if (
      !isCheckoutQuoteReady({
        hasQuote: Boolean(quoteQuery.data),
        isError: quoteQuery.isError,
        isFetching: quoteQuery.isFetching,
      })
    ) {
      setPayError("Wait for the server shipping quote before paying.");
      return;
    }

    setPaying(true);
    try {
      const validated = await validateCartAgainstCatalog(items);
      replaceItems(validated.items);
      if (validated.items.length === 0) {
        setPayError("No sellable items remain in the cart.");
        return;
      }

      const addresses = await queryClient.fetchQuery({
        queryKey: addressKeys.all,
        queryFn: listAddresses,
        staleTime: 0,
      });
      const address = addresses.find((row) => row.id === addressId);
      if (!address) {
        setAddressId(null);
        setPayError("Select a shipping address before paying.");
        return;
      }

      const payloadItems = checkoutItemsPayload(validated.items);
      const fingerprint = checkoutQuoteFingerprint(address, payloadItems);
      // Re-quote after cart and address refresh so Snap cannot open on a stale displayed total.
      const freshQuote = await queryClient.fetchQuery({
        queryKey: checkoutKeys.quote(address.id, fingerprint),
        queryFn: () =>
          quoteCheckout({
            address_id: address.id,
            items: payloadItems,
          }),
        staleTime: 0,
      });

      if (!quoteQuery.data || !checkoutMoneyMatches(quoteQuery.data, freshQuote)) {
        setPayMessage("Shipping totals changed. Review the new amount, then pay again.");
        return;
      }

      // Send only the address and size lines. Shipping and totals are priced again on checkout.
      const result = await checkoutMutation.mutateAsync({
        address_id: address.id,
        items: payloadItems,
      });

      // Order + stock reservation already exist server-side — clear cart even if Snap is closed/retried from /account/orders.
      clearCart();

      if (!checkoutMoneyMatches(freshQuote, result)) {
        setPayError(
          `Order ${result.order_number} was created with an updated total. Continue payment from Orders after reviewing the charged amount.`,
        );
        return;
      }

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
    } finally {
      setPaying(false);
    }
  };

  const quoting = Boolean(selectedAddress) && quoteQuery.isFetching && !quoteQuery.data;
  const refreshingQuote = Boolean(selectedAddress) && quoteQuery.isFetching && Boolean(quoteQuery.data);
  const quoteReady = isCheckoutQuoteReady({
    hasQuote: Boolean(quoteQuery.data),
    isError: quoteQuery.isError,
    isFetching: quoteQuery.isFetching,
  });
  const busy = checkoutMutation.isPending || validating || paying || quoteQuery.isFetching;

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
            {items.map((item) => {
              const quoted = quotedLineByVariant.get(item.product_variant_id);
              const lineTotal = quoted?.subtotal ?? item.unit_price * item.quantity;
              return (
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
                  <p className="text-sm font-semibold tabular-nums">{formatIDR(lineTotal)}</p>
                </li>
              );
            })}
          </ul>
        )}

        {!addressId && items.length > 0 ? (
          <p className="text-sm text-muted-foreground">
            Select a shipping address to calculate shipping and the payable total.
          </p>
        ) : null}
        {quoting ? (
          <p className="text-sm text-muted-foreground" role="status">
            Calculating shipping…
          </p>
        ) : null}
        {refreshingQuote ? (
          <p className="text-sm text-muted-foreground" role="status">
            Updating shipping…
          </p>
        ) : null}
        {quoteQuery.isError ? (
          <p className="text-sm text-destructive" role="alert">
            {getErrorMessage(quoteQuery.error, "Unable to quote shipping for this address")}
          </p>
        ) : null}
        {quoteQuery.data && !quoting ? (
          <OrderMoneySummary
            items_subtotal={quoteQuery.data.items_subtotal}
            shipping_fee={quoteQuery.data.shipping_fee}
            total_amount={quoteQuery.data.total_amount}
            city={quoteQuery.data.city}
          />
        ) : null}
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
          disabled={busy || items.length === 0 || !selectedAddress || !quoteReady}
          onClick={() => {
            void onPay();
          }}
        >
          {checkoutMutation.isPending || paying ? "Checking totals…" : "Pay with Midtrans"}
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
