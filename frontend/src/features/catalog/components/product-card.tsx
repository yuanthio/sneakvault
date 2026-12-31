"use client";

import Image from "next/image";
import Link from "next/link";
import { motion, useReducedMotion } from "motion/react";
import { useEffect, useState } from "react";

import { Badge } from "@/components/ui/badge";
import { formatIDR } from "@/lib/format";
import { resolveProductImageSrc } from "@/lib/product-image";

import { descriptionSnippet } from "../routes";
import { LOW_STOCK_LABEL, productStockStatus } from "../stock";
import type { ProductListItem } from "../types";

type ProductCardProps = {
  product: ProductListItem;
  index?: number;
};

export function ProductCard({ product, index = 0 }: ProductCardProps) {
  const reduceMotion = useReducedMotion();
  const [mounted, setMounted] = useState(false);
  const priceLabel =
    product.min_price === product.max_price
      ? formatIDR(product.min_price)
      : `${formatIDR(product.min_price)} – ${formatIDR(product.max_price)}`;
  const snippet = descriptionSnippet(product.description);
  const stock = productStockStatus(product);

  useEffect(() => {
    setMounted(true);
  }, []);

  const card = (
    <Link
      href={`/products/${encodeURIComponent(product.slug)}`}
      className="group block cursor-pointer outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <div className="relative aspect-[4/5] w-full overflow-hidden border border-border/80 bg-[#dfe4ea] transition-colors duration-150 group-hover:border-foreground/40">
        {product.primary_image ? (
          <Image
            src={resolveProductImageSrc(product.primary_image)}
            alt={product.name}
            fill
            sizes="(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 33vw"
            className="object-cover transition-[filter] duration-150 group-hover:brightness-[0.97]"
          />
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
            No image
          </div>
        )}
        {stock?.level === "sold_out" ? (
          <Badge className="absolute left-3 top-3" variant="secondary">
            {stock.label}
          </Badge>
        ) : null}
        {stock?.level === "low" ? (
          <Badge className="absolute left-3 top-3 bg-[var(--sv-accent)] text-[var(--sv-ink)]">
            {LOW_STOCK_LABEL}
          </Badge>
        ) : null}
      </div>

      <div className="mt-4 space-y-1.5">
        <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">
          {product.brand} · {product.category_name}
        </p>
        <h3 className="font-[family-name:var(--font-display)] text-lg font-bold leading-tight tracking-tight text-foreground transition-colors duration-150 group-hover:text-foreground/75">
          {product.name}
        </h3>
        {snippet ? (
          <p className="line-clamp-2 text-sm leading-relaxed text-muted-foreground">{snippet}</p>
        ) : null}
        <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
          <p className="text-sm text-foreground/85">{priceLabel}</p>
          {stock && stock.level !== "sold_out" ? (
            <p className="text-xs tabular-nums text-muted-foreground">{stock.label}</p>
          ) : null}
        </div>
      </div>
    </Link>
  );

  if (!mounted || reduceMotion) {
    return <article>{card}</article>;
  }

  return (
    <motion.article
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.2, delay: Math.min(index * 0.03, 0.15), ease: [0.22, 1, 0.36, 1] }}
    >
      {card}
    </motion.article>
  );
}
