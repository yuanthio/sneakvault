import { api } from "@/lib/api";

import type { ApiSuccess } from "@/features/catalog";
import { isWishlistProductId } from "./product-id";
import type { WishlistItem } from "./types";

export async function listWishlist(): Promise<WishlistItem[]> {
  const { data } = await api.get<ApiSuccess<WishlistItem[]>>("/wishlist");
  return data.data;
}

export async function addWishlistItem(productId: string): Promise<void> {
  if (!isWishlistProductId(productId)) {
    throw new Error("invalid product id");
  }
  await api.post("/wishlist", { product_id: productId });
}

export async function removeWishlistItem(productId: string): Promise<void> {
  if (!isWishlistProductId(productId)) {
    throw new Error("invalid product id");
  }
  await api.delete(`/wishlist/${productId}`);
}
