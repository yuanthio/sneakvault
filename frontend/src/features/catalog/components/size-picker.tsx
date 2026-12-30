"use client";

import { Minus, Plus } from "@phosphor-icons/react";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { useCartStore } from "@/features/cart";
import { formatIDR, formatShoeSize } from "@/lib/format";

import type { ProductVariant } from "../types";

type SizePickerProps = {
  productId: string;
  productSlug: string;
  productName: string;
  imageUrl?: string;
  variants: ProductVariant[];
};

export function SizePicker({
  productId,
  productSlug,
  productName,
  imageUrl = "",
  variants,
}: SizePickerProps) {
  const addItem = useCartStore((state) => state.addItem);
  const openDrawer = useCartStore((state) => state.openDrawer);
  const sorted = useMemo(
    () => [...variants].sort((a, b) => Number(a.size) - Number(b.size)),
    [variants],
  );
  const firstAvailable = sorted.find((variant) => variant.available);
  const [selectedId, setSelectedId] = useState(firstAvailable?.id ?? "");
  const [quantity, setQuantity] = useState(1);
  const [addedLabel, setAddedLabel] = useState<string | null>(null);

  const selected = sorted.find((variant) => variant.id === selectedId) ?? null;
  const maxQty = selected?.stock ?? 0;

  const selectSize = (variant: ProductVariant) => {
    if (!variant.available) {
      return;
    }
    setSelectedId(variant.id);
    setQuantity(1);
    setAddedLabel(null);
  };

  const clampQuantity = (next: number) => {
    if (maxQty <= 0) {
      return 1;
    }
    return Math.min(Math.max(1, next), maxQty);
  };

  const onAddToCart = () => {
    if (!selected?.available) {
      return;
    }
    addItem({
      product_id: productId,
      product_variant_id: selected.id,
      product_name: productName,
      product_slug: productSlug,
      size: selected.size,
      sku: selected.sku,
      unit_price: selected.price,
      quantity,
      stock: selected.stock,
      image_url: imageUrl,
    });
    const added = `${formatShoeSize(selected.size)} · qty ${quantity} added`;
    setAddedLabel(added);
    toast.success(`${productName}: ${added}`);
    openDrawer();
  };

  return (
    <div className="space-y-6">
      <div>
        <div className="mb-3 flex items-end justify-between gap-3">
          <h2 className="text-sm font-medium text-foreground">Select size</h2>
          {selected ? (
            <p className="text-xs text-muted-foreground">
              {selected.available
                ? `${selected.stock} left · ${formatShoeSize(selected.size)}`
                : "Out of stock"}
            </p>
          ) : null}
        </div>

        <div className="grid grid-cols-4 gap-2 sm:grid-cols-5">
          {sorted.map((variant) => {
            const isSelected = variant.id === selectedId;
            return (
              <button
                key={variant.id}
                type="button"
                disabled={!variant.available}
                onClick={() => selectSize(variant)}
                aria-pressed={isSelected}
                aria-label={
                  variant.available
                    ? `${formatShoeSize(variant.size)}, ${variant.stock} in stock`
                    : `${formatShoeSize(variant.size)}, out of stock`
                }
                className={[
                  "h-11 rounded-md border text-sm font-medium transition-colors duration-150",
                  !variant.available
                    ? "cursor-not-allowed border-border/60 bg-muted/40 text-muted-foreground line-through"
                    : isSelected
                      ? "border-foreground bg-foreground text-primary-foreground"
                      : "border-border bg-white text-foreground hover:bg-muted",
                ].join(" ")}
              >
                {formatShoeSize(variant.size).replace("EU ", "")}
              </button>
            );
          })}
        </div>
      </div>

      <div className="space-y-3">
        <div className="flex items-center justify-between gap-3">
          <p className="text-sm font-medium text-foreground">Quantity</p>
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="icon-sm"
              disabled={!selected?.available || quantity <= 1}
              onClick={() => setQuantity((prev) => clampQuantity(prev - 1))}
              aria-label="Decrease quantity"
            >
              <Minus size={14} weight="bold" />
            </Button>
            <span className="min-w-8 text-center text-sm font-semibold tabular-nums">{quantity}</span>
            <Button
              type="button"
              variant="outline"
              size="icon-sm"
              disabled={!selected?.available || quantity >= maxQty}
              onClick={() => setQuantity((prev) => clampQuantity(prev + 1))}
              aria-label="Increase quantity"
            >
              <Plus size={14} weight="bold" />
            </Button>
          </div>
        </div>

        <div className="flex items-baseline justify-between gap-3 border-t border-border/70 pt-4">
          <div>
            <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">Unit price</p>
            <p className="mt-1 font-[family-name:var(--font-display)] text-2xl font-bold tracking-tight">
              {formatIDR(selected?.price ?? 0)}
            </p>
          </div>
          <Button type="button" size="lg" disabled={!selected?.available} onClick={onAddToCart}>
            Add to cart
          </Button>
        </div>
        <p className="text-xs text-muted-foreground">
          {addedLabel
            ? addedLabel
            : selected?.available
              ? `${productName} · EU ${selected.size} ready · qty capped at stock.`
              : "Choose an in-stock size to continue."}
        </p>
      </div>
    </div>
  );
}
