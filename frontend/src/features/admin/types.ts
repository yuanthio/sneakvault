import type { Category, ProductDetail, ProductListItem } from "@/features/catalog";
import type { OrderSummary } from "@/features/orders";

export type AdminProductListItem = ProductListItem & { is_active: boolean };

export type AdminProductDetail = {
  product: ProductDetail;
  is_active: boolean;
};

export type { Category, OrderSummary };
