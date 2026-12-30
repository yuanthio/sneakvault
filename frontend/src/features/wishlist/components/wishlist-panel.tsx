"use client";

import Image from "next/image";
import Link from "next/link";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";
import { resolveProductImageSrc } from "@/lib/product-image";

import { useRemoveWishlistMutation, useWishlistQuery } from "../hooks";

export function WishlistPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const wishlistQuery = useWishlistQuery(Boolean(accessToken));
  const removeMutation = useRemoveWishlistMutation();

  return (
    <main className="mx-auto w-full max-w-5xl px-6 py-12 sm:px-10">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
          Account
        </p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
          Wishlist
        </h1>
        <p className="mt-2 max-w-md text-sm text-muted-foreground">
          Saved pairs stay here until you move them to the cart.
        </p>
      </FadeIn>

      <div className="mt-10 space-y-4">
        {wishlistQuery.isLoading ? (
          <p className="text-sm text-muted-foreground">Loading wishlist…</p>
        ) : null}
        {wishlistQuery.isError ? (
          <p className="text-sm text-destructive" role="alert">
            {getErrorMessage(wishlistQuery.error, "Unable to load wishlist")}
          </p>
        ) : null}
        {wishlistQuery.data?.length === 0 ? (
          <div className="border border-dashed border-border px-6 py-12 text-center">
            <p className="font-[family-name:var(--font-display)] text-xl font-bold">No saved products yet</p>
            <p className="mt-2 text-sm text-muted-foreground">Save a pair from its product page.</p>
          </div>
        ) : null}
        {wishlistQuery.data?.map((item) => (
          <article
            key={item.product_id}
            className="flex flex-col gap-4 border border-border bg-white p-4 sm:flex-row sm:items-center"
          >
            <div className="relative h-28 w-24 overflow-hidden bg-[#dfe4ea]">
              {item.primary_image ? (
                <Image src={resolveProductImageSrc(item.primary_image)} alt={item.name} fill className="object-cover" sizes="96px" />
              ) : null}
            </div>
            <div className="flex-1 space-y-1">
              <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">
                {item.brand}
              </p>
              <Link href={`/products/${item.slug}`} className="font-[family-name:var(--font-display)] text-xl font-bold">
                {item.name}
              </Link>
              <p className="text-sm">{formatIDR(item.min_price)}</p>
            </div>
            <Button
              type="button"
              variant="outline"
              onClick={() => removeMutation.mutate(item.product_id)}
              disabled={removeMutation.isPending}
            >
              Remove
            </Button>
          </article>
        ))}
      </div>
    </main>
  );
}
