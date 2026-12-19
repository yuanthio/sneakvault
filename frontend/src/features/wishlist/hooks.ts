"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { addWishlistItem, listWishlist, removeWishlistItem } from "./api";

export const wishlistKeys = {
  all: ["wishlist"] as const,
};

export function useWishlistQuery(enabled: boolean) {
  return useQuery({
    queryKey: wishlistKeys.all,
    queryFn: listWishlist,
    enabled,
  });
}

export function useAddWishlistMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: addWishlistItem,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: wishlistKeys.all }),
  });
}

export function useRemoveWishlistMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: removeWishlistItem,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: wishlistKeys.all }),
  });
}
