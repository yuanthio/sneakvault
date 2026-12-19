"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import type { Address } from "../types";

type AddressListProps = {
  addresses: Address[];
  emptyLabel?: string;
  selectable?: boolean;
  selectedId?: string | null;
  onSelect?: (address: Address) => void;
  manageable?: boolean;
  busyId?: string | null;
  onEdit?: (address: Address) => void;
  onDelete?: (address: Address) => void;
  onSetDefault?: (address: Address) => void;
};

export function AddressList({
  addresses,
  emptyLabel = "No shipping addresses yet.",
  selectable = false,
  selectedId = null,
  onSelect,
  manageable = false,
  busyId = null,
  onEdit,
  onDelete,
  onSetDefault,
}: AddressListProps) {
  if (addresses.length === 0) {
    return <p className="text-sm text-muted-foreground">{emptyLabel}</p>;
  }

  return (
    <ul className="space-y-3">
      {addresses.map((address) => {
        const selected = selectedId === address.id || (!selectedId && address.is_default);
        const busy = busyId === address.id;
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
              {manageable ? (
                <div className="mt-3 flex flex-wrap gap-2">
                  <Button type="button" variant="outline" size="sm" onClick={() => onEdit?.(address)} disabled={busy}>
                    Edit
                  </Button>
                  {!address.is_default ? (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => onSetDefault?.(address)}
                      disabled={busy}
                    >
                      Make primary
                    </Button>
                  ) : null}
                  <Button
                    type="button"
                    variant="destructive"
                    size="sm"
                    onClick={() => onDelete?.(address)}
                    disabled={busy}
                  >
                    {busy ? "Working…" : "Delete"}
                  </Button>
                </div>
              ) : null}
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
