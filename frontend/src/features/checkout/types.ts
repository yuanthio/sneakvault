export type CheckoutItemRequest = {
  product_variant_id: string;
  quantity: number;
};

export type CheckoutRequest = {
  address_id: string;
  items: CheckoutItemRequest[];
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
  total_amount: number;
  snap_token: string;
  snap_redirect_url: string;
  items: CheckoutItemResponse[];
};

export type ApiSuccess<T> = {
  success: boolean;
  data: T;
};
