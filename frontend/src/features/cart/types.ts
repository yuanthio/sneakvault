/** Cart line keyed by product_id + product_variant_id (shoe size). */
export type CartItem = {
  product_id: string;
  product_variant_id: string;
  product_name: string;
  product_slug: string;
  size: string;
  sku: string;
  /** Display price only — checkout totals are recalculated on the backend. */
  unit_price: number;
  quantity: number;
  /** Last known available stock used to clamp quantity. */
  stock: number;
  image_url: string;
};

export type AddCartItemInput = {
  product_id: string;
  product_variant_id: string;
  product_name: string;
  product_slug: string;
  size: string;
  sku: string;
  unit_price: number;
  quantity: number;
  stock: number;
  image_url?: string;
};

export function cartLineKey(productId: string, variantId: string): string {
  return `${productId}:${variantId}`;
}
