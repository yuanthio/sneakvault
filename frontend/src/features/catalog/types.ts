export type ApiSuccess<T> = {
  success: boolean;
  data: T;
  meta?: CatalogMeta;
};

export type CatalogMeta = {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
};

export type Category = {
  id: string;
  name: string;
  slug: string;
  description: string;
};

export type BrandOption = {
  name: string;
  product_count: number;
};

export type ProductListItem = {
  id: string;
  category_id: string;
  category_slug: string;
  category_name: string;
  name: string;
  slug: string;
  brand: string;
  description: string;
  base_price: number;
  min_price: number;
  max_price: number;
  total_stock: number;
  /** Sizes with stock above 0. */
  available_size_count: number;
  /** Sizes with 1–3 pairs left. */
  low_stock_size_count: number;
  primary_image: string;
  created_at: string;
};

export type ProductImage = {
  id: string;
  image_url: string;
  is_primary: boolean;
  sort_order: number;
};

export type ProductVariant = {
  id: string;
  size: string;
  sku: string;
  price: number;
  stock: number;
  available: boolean;
};

export type ProductDetail = {
  id: string;
  category_id: string;
  category_slug: string;
  category_name: string;
  name: string;
  slug: string;
  brand: string;
  description: string;
  base_price: number;
  min_price: number;
  max_price: number;
  total_stock: number;
  images: ProductImage[];
  variants: ProductVariant[];
  created_at: string;
  updated_at: string;
};

export type ProductSort = "newest" | "price_asc" | "price_desc";

export type CatalogFilters = {
  page: number;
  pageSize: number;
  q: string;
  category: string;
  brand: string;
  size: string;
  minPrice: string;
  maxPrice: string;
  inStock: boolean;
  sort: ProductSort;
};

export type ProductPage = {
  items: ProductListItem[];
  meta: CatalogMeta;
};
