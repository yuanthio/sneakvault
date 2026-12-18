"use client";

import { useEffect, useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { getErrorMessage } from "@/lib/errors";

import { useAddressesQuery } from "../hooks";
import { useAuthStore } from "../store";
import type { Address } from "../types";
import { AddressList } from "./address-list";

type CheckoutAddressSectionProps = {
  selectedId?: string | null;
  onSelect?: (address: Address) => void;
  /** When false, omit the page-level heading (used inside CheckoutView). */
  showHeading?: boolean;
};

export function CheckoutAddressSection({
  selectedId: controlledSelectedId,
  onSelect,
  showHeading = true,
}: CheckoutAddressSectionProps = {}) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const addressesQuery = useAddressesQuery(Boolean(accessToken));
  const [internalSelectedId, setInternalSelectedId] = useState<string | null>(null);
  const selectedId = controlledSelectedId !== undefined ? controlledSelectedId : internalSelectedId;

  useEffect(() => {
    if (!addressesQuery.data?.length) {
      return;
    }
    const primary = addressesQuery.data.find((item) => item.is_default) ?? addressesQuery.data[0];
    if (controlledSelectedId !== undefined) {
      if (!controlledSelectedId) {
        onSelect?.(primary);
      }
      return;
    }
    setInternalSelectedId((current) => current ?? primary.id);
  }, [addressesQuery.data, controlledSelectedId, onSelect]);

  const selected: Address | undefined = addressesQuery.data?.find((item) => item.id === selectedId);

  const body = (
    <>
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
          onSelect={(address) => {
            if (onSelect) {
              onSelect(address);
            } else {
              setInternalSelectedId(address.id);
            }
          }}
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
    </>
  );

  if (!showHeading) {
    return <div className="space-y-6">{body}</div>;
  }

  return (
    <FadeIn className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Shipping
        </p>
        <h2 className="mt-3 font-[family-name:var(--font-display)] text-2xl font-extrabold tracking-tight">
          Shipping destination
        </h2>
        <p className="mt-2 max-w-lg text-sm text-muted-foreground">
          Choose which saved address will be snapshotted onto the order at payment time.
        </p>
      </div>
      {body}
    </FadeIn>
  );
}
