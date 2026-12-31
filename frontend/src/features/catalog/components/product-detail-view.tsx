"use client";

import Link from "next/link";
import { notFound } from "next/navigation";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { ProductReviewsSection, type ProductReviewsPage } from "@/features/review";
import { WishlistButton } from "@/features/wishlist";
import { formatIDR } from "@/lib/format";

import { isCatalogNotFound, useProductDetailQuery } from "../hooks";
import type { ProductDetail } from "../types";
import { ProductGallery } from "./product-gallery";
import { SizeGuide } from "./size-guide";
import { SizePicker } from "./size-picker";

type ProductDetailViewProps = {
  initialProduct: ProductDetail;
  initialReviews: ProductReviewsPage;
};

export function ProductDetailView({ initialProduct, initialReviews }: ProductDetailViewProps) {
  const productQuery = useProductDetailQuery(initialProduct.slug, initialProduct);
  const product = productQuery.data ?? initialProduct;

  // The product was hidden or deactivated after this page rendered. Only a
  // result from this visit counts, so an older cached 404 cannot hide a restored product.
  if (productQuery.isFetchedAfterMount && isCatalogNotFound(productQuery.error)) {
    notFound();
  }

  const priceLabel =
    product.min_price === product.max_price
      ? formatIDR(product.min_price)
      : `${formatIDR(product.min_price)} – ${formatIDR(product.max_price)}`;

  return (
    <main className="mx-auto w-full max-w-6xl px-6 py-10 sm:px-10 sm:py-14">
      <FadeIn className="mb-8">
        <nav aria-label="Breadcrumb" className="text-sm text-muted-foreground">
          <ol className="flex flex-wrap items-center gap-2">
            <li>
              <Link href="/catalog" className="hover:text-foreground hover:underline underline-offset-4">
                Catalog
              </Link>
            </li>
            <li aria-hidden="true">/</li>
            <li>
              <Link
                href={`/categories/${encodeURIComponent(product.category_slug)}`}
                className="hover:text-foreground hover:underline underline-offset-4"
              >
                {product.category_name}
              </Link>
            </li>
            <li aria-hidden="true">/</li>
            <li className="text-foreground" aria-current="page">
              {product.name}
            </li>
          </ol>
        </nav>
      </FadeIn>

      <div className="grid gap-10 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)] lg:gap-14">
        <FadeIn>
          <ProductGallery images={product.images} productName={product.name} />
        </FadeIn>

        <FadeIn delay={0.04} className="space-y-8 lg:pt-2">
          <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="secondary">{product.brand}</Badge>
              <Badge variant="outline">{product.category_name}</Badge>
              {product.total_stock <= 0 ? <Badge variant="destructive">Sold out</Badge> : null}
            </div>
            <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight sm:text-5xl">
              {product.name}
            </h1>
            <p className="text-lg text-foreground">{priceLabel}</p>
            <p className="max-w-prose text-sm leading-relaxed text-muted-foreground sm:text-base">
              {product.description}
            </p>
            <WishlistButton productId={product.id} />
          </div>

          <SizePicker
            productId={product.id}
            productSlug={product.slug}
            productName={product.name}
            imageUrl={
              product.images.find((image) => image.is_primary)?.image_url ??
              product.images[0]?.image_url ??
              ""
            }
            variants={product.variants}
          />
          <SizeGuide availableSizes={product.variants.map((variant) => variant.size)} />
        </FadeIn>
      </div>

      <ProductReviewsSection slug={product.slug} initialReviews={initialReviews} />
    </main>
  );
}
