"use client";

import { Minus, Plus, ShoppingCart, Trash, X } from "@phosphor-icons/react";
import Image from "next/image";
import Link from "next/link";
import { useEffect, useState, useTransition } from "react";

import { SlideOver } from "@/components/motion/slide-over";
import { Button } from "@/components/ui/button";
import { formatIDR, formatShoeSize } from "@/lib/format";
import { resolveProductImageSrc } from "@/lib/product-image";

import { useCartStore } from "../store";
import { validateCartAgainstCatalog } from "../validate-stock";

export function CartDrawer() {
  const open = useCartStore((state) => state.drawerOpen);
  const closeDrawer = useCartStore((state) => state.closeDrawer);
  const items = useCartStore((state) => state.items);
  const increment = useCartStore((state) => state.increment);
  const decrement = useCartStore((state) => state.decrement);
  const removeItem = useCartStore((state) => state.removeItem);
  const replaceItems = useCartStore((state) => state.replaceItems);
  const subtotal = useCartStore((state) => state.subtotal);
  const [pending, startTransition] = useTransition();
  const [stockNotice, setStockNotice] = useState<string | null>(null);

  useEffect(() => {
    if (!open) {
      return;
    }
    let cancelled = false;
    startTransition(async () => {
      if (!useCartStore.persist.hasHydrated()) {
        await new Promise<void>((resolve) => {
          const unsub = useCartStore.persist.onFinishHydration(() => {
            unsub();
            resolve();
          });
        });
      }
      if (cancelled) {
        return;
      }
      const snapshot = useCartStore.getState().items;
      if (snapshot.length === 0) {
        setStockNotice(null);
        return;
      }
      const result = await validateCartAgainstCatalog(snapshot);
      if (cancelled) {
        return;
      }
      replaceItems(result.items);
      if (result.removedCount > 0 || result.adjustedCount > 0) {
        setStockNotice(
          result.removedCount > 0
            ? "Some sizes were removed because stock changed."
            : "Quantities were adjusted to match current stock.",
        );
      } else {
        setStockNotice(null);
      }
    });
    return () => {
      cancelled = true;
    };
  }, [open, replaceItems]);

  return (
    <SlideOver open={open} onClose={closeDrawer} title="Shopping cart">
      <div className="flex items-center justify-between border-b border-border/70 px-5 py-4">
        <div className="flex items-center gap-2">
          <ShoppingCart size={18} weight="bold" />
          <h2 className="font-[family-name:var(--font-display)] text-lg font-bold">Cart</h2>
        </div>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label="Close cart"
          onClick={closeDrawer}
        >
          <X size={16} weight="bold" />
        </Button>
      </div>

      <div className="flex min-h-0 flex-1 flex-col">
        <div className="flex-1 overflow-y-auto px-5 py-5">
          {pending ? (
            <p className="mb-3 text-xs text-muted-foreground">Checking live stock…</p>
          ) : null}
          {stockNotice ? (
            <p className="mb-3 text-xs text-muted-foreground" role="status">
              {stockNotice}
            </p>
          ) : null}

          {items.length === 0 ? (
            <div className="space-y-3 py-10 text-center">
              <p className="text-sm text-muted-foreground">Your cart is empty.</p>
              <Link
                href="/catalog"
                onClick={closeDrawer}
                className="inline-flex h-8 items-center justify-center rounded-lg border border-border bg-background px-2.5 text-sm font-medium hover:bg-muted"
              >
                Browse catalog
              </Link>
            </div>
          ) : (
            <ul className="space-y-4">
              {items.map((item) => (
                <li
                  key={`${item.product_id}:${item.product_variant_id}`}
                  className="flex gap-3 border-b border-border/60 pb-4 last:border-b-0"
                >
                  <div className="relative h-20 w-20 shrink-0 overflow-hidden rounded-md bg-muted">
                    {item.image_url ? (
                      <Image
                        src={resolveProductImageSrc(item.image_url)}
                        alt={item.product_name}
                        fill
                        className="object-cover"
                        sizes="80px"
                      />
                    ) : null}
                  </div>
                  <div className="min-w-0 flex-1 space-y-2">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0">
                        <Link
                          href={`/products/${item.product_slug}`}
                          className="line-clamp-2 text-sm font-medium text-foreground hover:underline"
                          onClick={closeDrawer}
                        >
                          {item.product_name}
                        </Link>
                        <p className="mt-0.5 text-xs text-muted-foreground">
                          {formatShoeSize(item.size)} · {formatIDR(item.unit_price)}
                        </p>
                      </div>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Remove ${item.product_name}`}
                        onClick={() => removeItem(item.product_id, item.product_variant_id)}
                      >
                        <Trash size={14} />
                      </Button>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-2">
                        <Button
                          type="button"
                          variant="outline"
                          size="icon-sm"
                          disabled={item.quantity <= 1}
                          aria-label="Decrease quantity"
                          onClick={() => decrement(item.product_id, item.product_variant_id)}
                        >
                          <Minus size={12} weight="bold" />
                        </Button>
                        <span className="min-w-6 text-center text-sm tabular-nums">{item.quantity}</span>
                        <Button
                          type="button"
                          variant="outline"
                          size="icon-sm"
                          disabled={item.quantity >= item.stock}
                          aria-label="Increase quantity"
                          onClick={() => increment(item.product_id, item.product_variant_id)}
                        >
                          <Plus size={12} weight="bold" />
                        </Button>
                      </div>
                      <p className="text-sm font-semibold tabular-nums">
                        {formatIDR(item.unit_price * item.quantity)}
                      </p>
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>

        {items.length > 0 ? (
          <div className="border-t border-border/70 px-5 py-4 space-y-3">
            <div className="flex items-center justify-between gap-3">
              <p className="text-sm text-muted-foreground">Subtotal</p>
              <p className="font-[family-name:var(--font-display)] text-xl font-bold tabular-nums">
                {formatIDR(subtotal())}
              </p>
            </div>
            <p className="text-xs text-muted-foreground">
              Final total is confirmed by the server at checkout.
            </p>
            <Link
              href="/checkout"
              onClick={closeDrawer}
              className="inline-flex h-9 w-full items-center justify-center rounded-lg bg-primary px-2.5 text-sm font-medium text-primary-foreground hover:bg-primary/80"
            >
              Checkout
            </Link>
          </div>
        ) : null}
      </div>
    </SlideOver>
  );
}
