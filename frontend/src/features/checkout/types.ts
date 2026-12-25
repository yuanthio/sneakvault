export type CheckoutItemRequest = {
  product_variant_id: string;
  quantity: number;
};

export type CheckoutRequest = {
  address_id: string;
  items: CheckoutItemRequest[];
  coupon_code?: string;
};

export type CheckoutItemResponse = {
  product_variant_id: string;
  product_name: string;
  size: string;
  unit_price: number;
  quantity: number;
  subtotal: number;
};

export type CheckoutResponse = {
  order_number: string;
  status: string;
  items_subtotal: number;
  shipping_fee: number;
  discount_amount: number;
  coupon_code?: string;
  total_amount: number;
  snap_token: string;
  snap_redirect_url: string;
  items: CheckoutItemResponse[];
};

export type CheckoutQuoteResponse = {
  items_subtotal: number;
  shipping_fee: number;
  discount_amount: number;
  coupon_code?: string;
  total_amount: number;
  city: string;
  items: CheckoutItemResponse[];
};

export type ApiSuccess<T> = {
  success: boolean;
  data: T;
};
