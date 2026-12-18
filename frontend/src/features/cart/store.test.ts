import { beforeEach, describe, expect, it } from "vitest";

import { cartStoreHelpers, useCartStore } from "./store";
import type { AddCartItemInput, CartItem } from "./types";

const memory = new Map<string, string>();

beforeEach(() => {
  memory.clear();
  Object.defineProperty(globalThis, "localStorage", {
    configurable: true,
    value: {
      getItem: (key: string) => memory.get(key) ?? null,
      setItem: (key: string, value: string) => {
        memory.set(key, value);
      },
      removeItem: (key: string) => {
        memory.delete(key);
      },
      clear: () => memory.clear(),
    },
  });
  useCartStore.setState({ items: [], drawerOpen: false });
});

const baseInput = (overrides: Partial<AddCartItemInput> = {}): AddCartItemInput => ({
  product_id: "p1",
  product_variant_id: "v1",
  product_name: "Air Max",
  product_slug: "air-max",
  size: "42",
  sku: "AM-42",
  unit_price: 1_000_000,
  quantity: 1,
  stock: 5,
  image_url: "/img.jpg",
  ...overrides,
});

describe("cartStoreHelpers.clampQuantity", () => {
  it("clamps to stock and drops invalid values", () => {
    expect(cartStoreHelpers.clampQuantity(3, 5)).toBe(3);
    expect(cartStoreHelpers.clampQuantity(9, 5)).toBe(5);
    expect(cartStoreHelpers.clampQuantity(0, 5)).toBe(0);
    expect(cartStoreHelpers.clampQuantity(2, 0)).toBe(0);
  });
});

describe("cartStoreHelpers.upsertItem", () => {
  it("adds a new line", () => {
    const items = cartStoreHelpers.upsertItem([], baseInput({ quantity: 2 }));
    expect(items).toHaveLength(1);
    expect(items[0].quantity).toBe(2);
  });

  it("merges duplicate product_id + product_variant_id and clamps to stock", () => {
    const initial = cartStoreHelpers.upsertItem([], baseInput({ quantity: 2, stock: 5 }));
    const merged = cartStoreHelpers.upsertItem(initial, baseInput({ quantity: 4, stock: 5 }));
    expect(merged).toHaveLength(1);
    expect(merged[0].quantity).toBe(5);
  });

  it("removes a line when quantity clamps to zero", () => {
    const initial: CartItem[] = [
      {
        ...baseInput({ quantity: 1, stock: 1 }),
        image_url: "/img.jpg",
      },
    ];
    const next = cartStoreHelpers.upsertItem(initial, baseInput({ quantity: 1, stock: 0 }));
    expect(next).toHaveLength(0);
  });
});

describe("useCartStore actions", () => {
  it("updates quantity, removes lines, and computes subtotal", () => {
    const store = useCartStore.getState();
    store.addItem(baseInput({ quantity: 2, unit_price: 100_000, stock: 5 }));
    store.addItem(
      baseInput({
        product_variant_id: "v2",
        size: "43",
        sku: "AM-43",
        quantity: 1,
        unit_price: 150_000,
        stock: 3,
      }),
    );

    expect(useCartStore.getState().itemCount()).toBe(3);
    expect(useCartStore.getState().subtotal()).toBe(350_000);

    useCartStore.getState().setQuantity("p1", "v1", 4);
    expect(useCartStore.getState().items.find((item) => item.product_variant_id === "v1")?.quantity).toBe(
      4,
    );

    useCartStore.getState().increment("p1", "v1");
    expect(useCartStore.getState().items.find((item) => item.product_variant_id === "v1")?.quantity).toBe(
      5,
    );

    useCartStore.getState().decrement("p1", "v2");
    expect(useCartStore.getState().items.some((item) => item.product_variant_id === "v2")).toBe(false);

    useCartStore.getState().removeItem("p1", "v1");
    expect(useCartStore.getState().items).toHaveLength(0);
    expect(useCartStore.getState().subtotal()).toBe(0);
  });
});
