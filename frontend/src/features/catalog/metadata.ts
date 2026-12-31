import type { Metadata } from "next";

import { absoluteSiteUrl, siteOrigin } from "@/lib/site-url";

import { landingImageSrc } from "./landing";
import { descriptionSnippet } from "./routes";
import type { Category, ProductDetail } from "./types";

const CATALOG_TITLE = "Catalog · SneakVault";
const CATALOG_DESCRIPTION = "Browse SneakVault sneakers by category, brand, size, price, and live stock.";

function openGraphImageUrl(resolved: string, origin: string): string | null {
  if (!resolved.startsWith("/")) {
    return resolved;
  }
  // Local object URLs may keep a query string. Page canonicals still reject query paths.
  if (resolved.startsWith("//") || resolved.includes("\\") || resolved.includes("#")) {
    return null;
  }
  try {
    const url = new URL(resolved, `${origin}/`);
    return url.origin === origin ? url.toString() : null;
  } catch {
    return null;
  }
}

function openGraphImage(raw: string | undefined, alt: string): { url: string; alt: string }[] | undefined {
  const resolved = landingImageSrc(raw);
  if (!resolved) {
    return undefined;
  }
  const url = openGraphImageUrl(resolved, siteOrigin());
  return url ? [{ url, alt }] : undefined;
}

function pageMetadata(input: {
  title: string;
  description: string;
  path: string;
  image?: string;
  imageAlt?: string;
}): Metadata {
  const origin = siteOrigin();
  const url = absoluteSiteUrl(input.path, origin);
  const images = openGraphImage(input.image, input.imageAlt ?? input.title);
  return {
    metadataBase: new URL(origin),
    title: input.title,
    description: input.description,
    alternates: { canonical: url },
    openGraph: {
      title: input.title,
      description: input.description,
      url,
      siteName: "SneakVault",
      type: "website",
      images,
    },
    twitter: {
      card: images ? "summary_large_image" : "summary",
      title: input.title,
      description: input.description,
      images: images?.map((image) => image.url),
    },
  };
}

// Filter query strings stay out of the canonical URL.
export function catalogMetadata(): Metadata {
  return pageMetadata({
    title: CATALOG_TITLE,
    description: CATALOG_DESCRIPTION,
    path: "/catalog",
  });
}

export function categoryMetadata(category: Category): Metadata {
  const description = category.description.trim() || `Shop ${category.name} footwear at SneakVault.`;
  return pageMetadata({
    title: `${category.name} · SneakVault`,
    description: descriptionSnippet(description, 160) || description,
    path: `/categories/${encodeURIComponent(category.slug)}`,
  });
}

function productOpenGraphImage(product: ProductDetail): string | undefined {
  const images = [...product.images].sort(
    (a, b) => Number(b.is_primary) - Number(a.is_primary) || a.sort_order - b.sort_order,
  );
  return images.find((image) => landingImageSrc(image.image_url))?.image_url;
}

export function productMetadata(product: ProductDetail): Metadata {
  const image = productOpenGraphImage(product);
  const description = descriptionSnippet(product.description, 160) || product.name;
  return pageMetadata({
    title: `${product.name} · SneakVault`,
    description,
    path: `/products/${encodeURIComponent(product.slug)}`,
    image,
    imageAlt: product.name,
  });
}

export function missingProductMetadata(): Metadata {
  return { title: "Product · SneakVault", robots: { index: false, follow: false } };
}

export function missingCategoryMetadata(): Metadata {
  return { title: "Category · SneakVault", robots: { index: false, follow: false } };
}
