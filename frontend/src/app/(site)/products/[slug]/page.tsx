import type { Metadata } from "next";
import { notFound } from "next/navigation";

import { ProductDetailView, fetchProductBySlug } from "@/features/catalog";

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
  if (!product) {
    notFound();
  }
  return <ProductDetailView initialProduct={product} />;
}
