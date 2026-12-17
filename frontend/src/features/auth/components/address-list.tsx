"use client";

import { Badge } from "@/components/ui/badge";

import type { Address } from "../types";

type AddressListProps = {
  addresses: Address[];
  emptyLabel?: string;
  selectable?: boolean;
  selectedId?: string | null;
  onSelect?: (address: Address) => void;
};

export function AddressList({
  addresses,
  emptyLabel = "No shipping addresses yet.",
  selectable = false,
  selectedId = null,
  onSelect,
}: AddressListProps) {
  if (addresses.length === 0) {
    return <p className="text-sm text-muted-foreground">{emptyLabel}</p>;
  }

  return (
    <ul className="space-y-3">
      {addresses.map((address) => {
        const selected = selectedId === address.id || (!selectedId && address.is_default);
        const content = (
          <>
            <div className="flex flex-wrap items-center gap-2">
              <p className="font-medium text-foreground">{address.recipient_name}</p>
              {address.is_default ? <Badge variant="secondary">Primary</Badge> : null}
              {selectable && selected ? <Badge>Selected for checkout</Badge> : null}
            </div>
            <p className="mt-1 text-sm text-muted-foreground">{address.phone}</p>
            <p className="mt-2 text-sm leading-relaxed text-foreground">
              {address.street_address}
              <br />
              {address.city}, {address.postal_code}
            </p>
          </>
        );

        if (!selectable) {
          return (
            <li
              key={address.id}
              className="rounded-xl border border-border/80 bg-white/70 px-4 py-3 backdrop-blur-sm"
            >
              {content}
            </li>
          );
        }

        return (
          <li key={address.id}>
            <button
              type="button"
              onClick={() => onSelect?.(address)}
              className={`w-full rounded-xl border px-4 py-3 text-left transition-colors ${
                selected
                  ? "border-foreground bg-accent/40"
                  : "border-border/80 bg-white/70 hover:border-foreground/40"
              }`}
            >
              {content}
            </button>
          </li>
        );
      })}
    </ul>
  );
}
