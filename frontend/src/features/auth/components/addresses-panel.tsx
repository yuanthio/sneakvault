"use client";

import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { getErrorMessage } from "@/lib/errors";

import { useAddressesQuery, useDeleteAddressMutation, useSetDefaultAddressMutation } from "../hooks";
import { useAuthStore } from "../store";
import type { Address } from "../types";
import { AddressForm } from "./address-form";
import { AddressList } from "./address-list";

export function AddressesPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const addressesQuery = useAddressesQuery(Boolean(accessToken));
  const deleteMutation = useDeleteAddressMutation();
  const defaultMutation = useSetDefaultAddressMutation();
  const [editing, setEditing] = useState<Address | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const busyId = deleteMutation.isPending
    ? deleteMutation.variables ?? null
    : defaultMutation.isPending
      ? defaultMutation.variables ?? null
      : null;

  const onDelete = async (address: Address) => {
    const confirmed = window.confirm(`Delete the address for ${address.recipient_name}?`);
    if (!confirmed) {
      return;
    }
    setActionError(null);
    try {
      await deleteMutation.mutateAsync(address.id);
      if (editing?.id === address.id) {
        setEditing(null);
      }
    } catch (error) {
      setActionError(getErrorMessage(error, "Unable to delete address"));
    }
  };

  const onSetDefault = async (address: Address) => {
    setActionError(null);
    try {
      await defaultMutation.mutateAsync(address.id);
    } catch (error) {
      setActionError(getErrorMessage(error, "Unable to set primary address"));
    }
  };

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
          {actionError ? (
            <p className="mb-3 text-sm text-destructive" role="alert">
              {actionError}
            </p>
          ) : null}
          {addressesQuery.data ? (
            <AddressList
              addresses={addressesQuery.data}
              manageable
              busyId={busyId}
              onEdit={setEditing}
              onDelete={(address) => {
                void onDelete(address);
              }}
              onSetDefault={(address) => {
                void onSetDefault(address);
              }}
            />
          ) : null}
        </div>
      </FadeIn>

      <FadeIn delay={0.08} className="rounded-2xl border border-border/80 bg-white/70 p-5 backdrop-blur-sm">
        <h2 className="font-[family-name:var(--font-display)] text-xl font-bold tracking-tight">
          {editing ? "Edit address" : "Add address"}
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          {editing ? "Changes apply to this saved destination only." : "Saved to your member account only."}
        </p>
        <div className="mt-5">
          <AddressForm
            address={editing}
            onSaved={() => setEditing(null)}
            onCancel={() => setEditing(null)}
          />
        </div>
      </FadeIn>
    </div>
  );
}
