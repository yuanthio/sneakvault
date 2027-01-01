export type ApiSuccess<T> = {
  success: boolean;
  data: T;
  meta?: OrderMeta;
};

export type OrderMeta = {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
};

export type OrderSummary = {
  order_number: string;
  status: string;
  total_amount: number;
  payment_type?: string;
  item_count: number;
  preview_images?: string[];
  created_at: string;
  paid_at?: string | null;
  shipped_at?: string | null;
  tracking_number?: string;
  can_continue_pay: boolean;
  can_cancel: boolean;
};

export type OrderItem = {
  id?: string;
  product_variant_id: string;
  product_id: string;
  product_slug: string;
  product_name: string;
  size: string;
  unit_price: number;
  quantity: number;
  subtotal: number;
};

export type ShippingAddress = {
  recipient_name: string;
  phone: string;
  street_address: string;
  city: string;
  postal_code: string;
};

export type OrderEmailConfirmationState = "none" | "pending" | "sent" | "unconfirmed";

export type OrderEmailConfirmation = {
  state: OrderEmailConfirmationState | string;
};

export type OrderDetail = {
  order_number: string;
  status: string;
  email_confirmation?: OrderEmailConfirmation;
  items_subtotal: number;
  shipping_fee: number;
  discount_amount: number;
  coupon_code?: string;
  total_amount: number;
  payment_type?: string;
  snap_token?: string;
  snap_redirect_url?: string;
  shipping_address: ShippingAddress;
  items: OrderItem[];
  created_at: string;
  updated_at: string;
  paid_at?: string | null;
  shipped_at?: string | null;
  delivered_at?: string | null;
  tracking_number?: string;
  can_continue_pay: boolean;
  can_cancel: boolean;
};
