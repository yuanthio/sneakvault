export { MAX_ORDER_PREVIEW_IMAGES, previewImagesFromOrder } from "@/features/orders/preview-images";

export function productDetailPath(productId: unknown): string | null {
  if (typeof productId !== "string") {
    return null;
  }
  const id = productId.trim();
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id)) {
    return null;
  }
  return `/admin/products/${id}`;
}
