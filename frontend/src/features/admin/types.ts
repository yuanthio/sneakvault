import type { Category, ProductDetail, ProductListItem } from "@/features/catalog";
import type { OrderDetail, OrderSummary } from "@/features/orders";

export type AdminProductListItem = ProductListItem & { is_active: boolean };

export type AdminProductDetail = {
  product: ProductDetail;
  is_active: boolean;
};

export type LowStockVariant = {
  product_id: string;
  product_name: string;
  product_slug: string;
  variant_id: string;
  size: string;
  sku: string;
  stock: number;
};

export type AdminDashboard = {
  product_count: number;
  orders_by_status: Record<string, number>;
  low_stock: LowStockVariant[];
};

export type { Category, OrderDetail, OrderSummary };
