"use client";

import { useEffect, useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { getErrorMessage } from "@/lib/errors";

import { useAddressesQuery } from "../hooks";
import { useAuthStore } from "../store";
import type { Address } from "../types";
import { AddressList } from "./address-list";

export function CheckoutAddressSection() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const addressesQuery = useAddressesQuery(Boolean(accessToken));
  const [selectedId, setSelectedId] = useState<string | null>(null);

  useEffect(() => {
    if (!addressesQuery.data?.length) {
      return;
    }
    const primary = addressesQuery.data.find((item) => item.is_default) ?? addressesQuery.data[0];
    setSelectedId((current) => current ?? primary.id);
  }, [addressesQuery.data]);

  const selected: Address | undefined = addressesQuery.data?.find((item) => item.id === selectedId);

  return (
    <FadeIn className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Checkout
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Shipping destination
        </h1>
        <p className="mt-2 max-w-lg text-sm text-muted-foreground">
          Choose which saved address will be used when Midtrans checkout lands in a later phase.
          Catalog cart wiring is not part of Phase 2.
        </p>
      </div>

      {addressesQuery.isLoading ? (
        <p className="text-sm text-muted-foreground">Loading addresses…</p>
      ) : null}
      {addressesQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(addressesQuery.error, "Unable to load addresses")}
        </p>
      ) : null}

      {addressesQuery.data ? (
        <AddressList
          addresses={addressesQuery.data}
          selectable
          selectedId={selectedId}
          onSelect={(address) => setSelectedId(address.id)}
          emptyLabel="Add a shipping address before checkout."
        />
      ) : null}

      {selected ? (
        <div className="rounded-xl border border-border/80 bg-accent/30 px-4 py-3 text-sm">
          <p className="font-medium text-foreground">Selected for this checkout session</p>
          <p className="mt-1 text-muted-foreground">
            {selected.recipient_name} · {selected.city} {selected.postal_code}
          </p>
        </div>
      ) : null}
    </FadeIn>
  );
}
