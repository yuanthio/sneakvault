"use client";

import { Heart } from "@phosphor-icons/react";
import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";

import { useAddWishlistMutation, useRemoveWishlistMutation, useWishlistQuery } from "../hooks";

type WishlistButtonProps = {
  productId: string;
};

export function WishlistButton({ productId }: WishlistButtonProps) {
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const accessToken = useAuthStore((state) => state.accessToken);
  const wishlistQuery = useWishlistQuery(Boolean(accessToken));
  const addMutation = useAddWishlistMutation();
  const removeMutation = useRemoveWishlistMutation();

  const saved = Boolean(wishlistQuery.data?.some((item) => item.product_id === productId));
  const pending = addMutation.isPending || removeMutation.isPending;

  const onClick = () => {
    if (!user) {
      router.push("/login?next=" + encodeURIComponent(window.location.pathname));
      return;
    }
    if (saved) {
      removeMutation.mutate(productId);
      return;
    }
    addMutation.mutate(productId);
  };

  return (
    <div className="space-y-2">
      <Button type="button" variant="outline" onClick={onClick} disabled={pending}>
        <Heart size={16} weight={saved ? "fill" : "regular"} />
        {saved ? "Saved to wishlist" : "Save to wishlist"}
      </Button>
      {addMutation.isError || removeMutation.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(addMutation.error ?? removeMutation.error, "Unable to update wishlist")}
        </p>
      ) : null}
    </div>
  );
}
