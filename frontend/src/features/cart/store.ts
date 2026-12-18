"use client";

import { create } from "zustand";
import { persist } from "zustand/middleware";

import type { AddCartItemInput, CartItem } from "./types";
import { cartLineKey } from "./types";

type CartState = {
  items: CartItem[];
  drawerOpen: boolean;
  openDrawer: () => void;
  closeDrawer: () => void;
  toggleDrawer: () => void;
  addItem: (input: AddCartItemInput) => void;
  setQuantity: (productId: string, variantId: string, quantity: number) => void;
  increment: (productId: string, variantId: string) => void;
  decrement: (productId: string, variantId: string) => void;
  removeItem: (productId: string, variantId: string) => void;
  replaceItems: (items: CartItem[]) => void;
  clear: () => void;
  itemCount: () => number;
  subtotal: () => number;
};

function clampQuantity(quantity: number, stock: number): number {
  if (!Number.isFinite(quantity) || quantity < 1) {
    return 0;
  }
  if (!Number.isFinite(stock) || stock < 1) {
    return 0;
  }
  return Math.min(Math.floor(quantity), Math.floor(stock));
}

function upsertItem(items: CartItem[], input: AddCartItemInput): CartItem[] {
  const key = cartLineKey(input.product_id, input.product_variant_id);
  const existingIndex = items.findIndex(
    (item) => cartLineKey(item.product_id, item.product_variant_id) === key,
  );

  if (existingIndex === -1) {
    const quantity = clampQuantity(input.quantity, input.stock);
    if (quantity < 1) {
      return items;
    }
    return [
      ...items,
      {
        product_id: input.product_id,
        product_variant_id: input.product_variant_id,
        product_name: input.product_name,
        product_slug: input.product_slug,
        size: input.size,
        sku: input.sku,
        unit_price: input.unit_price,
        quantity,
        stock: input.stock,
        image_url: input.image_url ?? "",
      },
    ];
  }

  const next = [...items];
  const current = next[existingIndex];
  // Latest catalog stock wins so sold-out sizes can clear the line.
  const stock = Math.max(0, input.stock);
  const quantity = clampQuantity(current.quantity + input.quantity, stock);
  if (quantity < 1) {
    next.splice(existingIndex, 1);
    return next;
  }
  next[existingIndex] = {
    ...current,
    product_name: input.product_name,
    product_slug: input.product_slug,
    size: input.size,
    sku: input.sku,
    unit_price: input.unit_price,
    stock,
    image_url: input.image_url || current.image_url,
    quantity,
  };
  return next;
}

export const useCartStore = create<CartState>()(
  persist(
    (set, get) => ({
      items: [],
      drawerOpen: false,

      openDrawer: () => set({ drawerOpen: true }),
      closeDrawer: () => set({ drawerOpen: false }),
      toggleDrawer: () => set((state) => ({ drawerOpen: !state.drawerOpen })),

      addItem: (input) => {
        set((state) => ({ items: upsertItem(state.items, input) }));
      },

      setQuantity: (productId, variantId, quantity) => {
        set((state) => {
          const next: CartItem[] = [];
          for (const item of state.items) {
            if (item.product_id !== productId || item.product_variant_id !== variantId) {
              next.push(item);
              continue;
            }
            const clamped = clampQuantity(quantity, item.stock);
            if (clamped >= 1) {
              next.push({ ...item, quantity: clamped });
            }
          }
          return { items: next };
        });
      },

      increment: (productId, variantId) => {
        const item = get().items.find(
          (row) => row.product_id === productId && row.product_variant_id === variantId,
        );
        if (!item) {
          return;
        }
        get().setQuantity(productId, variantId, item.quantity + 1);
      },

      decrement: (productId, variantId) => {
        const item = get().items.find(
          (row) => row.product_id === productId && row.product_variant_id === variantId,
        );
        if (!item) {
          return;
        }
        get().setQuantity(productId, variantId, item.quantity - 1);
      },

      removeItem: (productId, variantId) => {
        set((state) => ({
          items: state.items.filter(
            (item) =>
              !(item.product_id === productId && item.product_variant_id === variantId),
          ),
        }));
      },

      replaceItems: (items) => set({ items }),

      clear: () => set({ items: [] }),

      itemCount: () => get().items.reduce((sum, item) => sum + item.quantity, 0),

      subtotal: () =>
        get().items.reduce((sum, item) => sum + item.unit_price * item.quantity, 0),
    }),
    {
      name: "sneakvault.cart",
      partialize: (state) => ({ items: state.items }),
    },
  ),
);

/** Pure helpers exported for Vitest (avoid coupling tests to Zustand persist). */
export const cartStoreHelpers = {
  clampQuantity,
  upsertItem,
};
