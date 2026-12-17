"use client";

import { FadeIn } from "@/components/motion/fade-in";
import { getErrorMessage } from "@/lib/errors";

import { useAddressesQuery } from "../hooks";
import { useAuthStore } from "../store";
import { AddressForm } from "./address-form";
import { AddressList } from "./address-list";

export function AddressesPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const addressesQuery = useAddressesQuery(Boolean(accessToken));

  return (
    <div className="mx-auto grid w-full max-w-5xl gap-10 px-6 py-12 sm:px-10 lg:grid-cols-[1.1fr_0.9fr]">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Account
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Shipping addresses
        </h1>
        <p className="mt-2 max-w-md text-sm text-muted-foreground">
          Add a delivery destination and mark one as primary for checkout.
        </p>

        <div className="mt-8">
          {addressesQuery.isLoading ? (
            <p className="text-sm text-muted-foreground">Loading addresses…</p>
          ) : null}
          {addressesQuery.isError ? (
            <p className="text-sm text-destructive" role="alert">
              {getErrorMessage(addressesQuery.error, "Unable to load addresses")}
            </p>
          ) : null}
          {addressesQuery.data ? <AddressList addresses={addressesQuery.data} /> : null}
        </div>
      </FadeIn>

      <FadeIn delay={0.08} className="rounded-2xl border border-border/80 bg-white/70 p-5 backdrop-blur-sm">
        <h2 className="font-[family-name:var(--font-display)] text-xl font-bold tracking-tight">
          Add address
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">Saved to your member account only.</p>
        <div className="mt-5">
          <AddressForm />
        </div>
      </FadeIn>
    </div>
  );
}
