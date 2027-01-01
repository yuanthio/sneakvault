import type { Category, ProductDetail, ProductListItem } from "@/features/catalog";
import type { OrderDetail, OrderSummary } from "@/features/orders";

export type AdminProductListItem = ProductListItem & { is_active: boolean };

export type AdminCategory = Category & { is_storefront: boolean };

export type UpsertCategoryPayload = {
  name: string;
  slug?: string;
  description?: string;
  /** Omitted on update to keep the stored value. */
  is_storefront?: boolean;
};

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

export type ShippingRate = {
  id: string;
  city: string;
  fee: number;
  is_default: boolean;
  created_at: string;
  updated_at: string;
};

export type UpsertShippingRatePayload = {
  city: string;
  fee: number;
  is_default?: boolean;
};

export type CouponDiscountType = "PERCENT" | "FIXED";

export type Coupon = {
  id: string;
  code: string;
  discount_type: CouponDiscountType;
  discount_value: number;
  min_subtotal: number;
  max_discount: number | null;
  usage_limit: number | null;
  per_user_limit: number;
  starts_at: string;
  ends_at: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export type UpsertCouponPayload = {
  code: string;
  discount_type: CouponDiscountType;
  discount_value: number;
  min_subtotal: number;
  max_discount: number | null;
  usage_limit: number | null;
  per_user_limit: number;
  starts_at: string;
  ends_at: string;
  is_active: boolean;
};

export type ReportProductSale = {
  product_id: string;
  product_name: string;
  product_slug: string;
  sold_quantity: number;
  line_subtotal: number;
};

export type ReportSoldOutSize = {
  product_id: string;
  product_name: string;
  product_slug: string;
  variant_id: string;
  size: string;
  sku: string;
  sold_quantity: number;
  order_count: number;
};

export type AdminReport = {
  start_date: string;
  end_date: string;
  revenue: number;
  items_subtotal: number;
  discount_amount: number;
  shipping_fee: number;
  paid_order_count: number;
  refund_amount: number;
  net_revenue: number;
  top_products: ReportProductSale[];
  sold_out_sizes: ReportSoldOutSize[];
};

export type { OrderDetail, OrderSummary };
