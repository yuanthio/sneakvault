import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";

import { PageSkeleton } from "@/components/ui/page-skeleton";
import { ProductDetailView, fetchProductBySlug, type ProductDetail } from "@/features/catalog";
import { fetchProductReviews } from "@/features/review";

type ProductPageProps = {
  params: Promise<{ slug: string }>;
};

export async function generateMetadata({ params }: ProductPageProps): Promise<Metadata> {
  const { slug } = await params;
  const product = await fetchProductBySlug(slug);
  if (!product) {
    return { title: "Product · SneakVault" };
  }
  return {
    title: `${product.name} · SneakVault`,
    description: product.description,
  };
}

export default async function ProductPage({ params }: ProductPageProps) {
  const { slug } = await params;
  const product = await fetchProductBySlug(slug);
  // Checked before the Suspense boundary starts streaming, so a hidden or
  // unknown product gets a real HTTP 404.
  if (!product) {
    notFound();
  }
  return (
    <Suspense fallback={<PageSkeleton />}>
      <ProductContent product={product} />
    </Suspense>
  );
}

async function ProductContent({ product }: { product: ProductDetail }) {
  const reviews = await fetchProductReviews(product.slug);
  return <ProductDetailView initialProduct={product} initialReviews={reviews} />;
}
