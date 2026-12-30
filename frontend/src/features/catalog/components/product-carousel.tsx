"use client";

import { CaretLeft, CaretRight } from "@phosphor-icons/react";
import Image from "next/image";
import Link from "next/link";
import { useReducedMotion } from "motion/react";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { formatIDR } from "@/lib/format";

import { landingImageSrc, productPath } from "../landing";
import type { ProductListItem } from "../types";

type ProductCarouselProps = {
  products: ProductListItem[];
};

export function ProductCarousel({ products }: ProductCarouselProps) {
  const reduceMotion = useReducedMotion();
  const slides = products.flatMap((product) => {
    const imageSrc = landingImageSrc(product.primary_image);
    return imageSrc ? [{ product, imageSrc }] : [];
  });
  const [index, setIndex] = useState(0);

  if (slides.length === 0) {
    return null;
  }

  const activeIndex = Math.min(index, slides.length - 1);
  const { product: current, imageSrc } = slides[activeIndex];
  const goTo = (next: number) => {
    const total = slides.length;
    setIndex(((next % total) + total) % total);
  };

  return (
    <section aria-roledescription="carousel" aria-label="Featured pairs" className="space-y-4">
      <div className="flex items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
            In the vault
          </p>
          <h2 className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tracking-tight">
            Featured pairs
          </h2>
        </div>
        {slides.length > 1 ? (
          <div className="flex gap-2">
            <Button
              type="button"
              variant="outline"
              size="icon-sm"
              aria-label="Previous pair"
              onClick={() => goTo(activeIndex - 1)}
            >
              <CaretLeft size={16} weight="bold" />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon-sm"
              aria-label="Next pair"
              onClick={() => goTo(activeIndex + 1)}
            >
              <CaretRight size={16} weight="bold" />
            </Button>
          </div>
        ) : null}
      </div>

      <Link
        href={productPath(current.slug)}
        className="grid overflow-hidden border border-border bg-white md:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)]"
      >
        <div className="relative aspect-[4/3] bg-[#dfe4ea] md:aspect-auto md:min-h-[22rem]">
          <Image
            src={imageSrc}
            alt={current.name}
            fill
            sizes="(max-width: 768px) 100vw, 55vw"
            className={reduceMotion ? "object-cover" : "object-cover transition-opacity duration-200"}
          />
        </div>
        <div className="flex flex-col justify-end gap-3 p-6 sm:p-8">
          <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">
            {current.brand} · {current.category_name}
          </p>
          <h3 className="font-[family-name:var(--font-display)] text-3xl font-bold tracking-tight">
            {current.name}
          </h3>
          <p className="text-sm text-foreground/85">
            {current.min_price === current.max_price
              ? formatIDR(current.min_price)
              : `${formatIDR(current.min_price)} – ${formatIDR(current.max_price)}`}
          </p>
          <p className="text-xs text-muted-foreground">
            {activeIndex + 1} / {slides.length}
          </p>
        </div>
      </Link>
    </section>
  );
}
