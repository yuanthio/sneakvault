"use client";

import Image from "next/image";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import { useState } from "react";

import { resolveProductImageSrc } from "@/lib/product-image";

import type { ProductImage } from "../types";

type ProductGalleryProps = {
  images: ProductImage[];
  productName: string;
};

export function ProductGallery({ images, productName }: ProductGalleryProps) {
  const reduceMotion = useReducedMotion();
  const ordered = [...images].sort((a, b) => {
    if (a.is_primary !== b.is_primary) {
      return a.is_primary ? -1 : 1;
    }
    return a.sort_order - b.sort_order;
  });
  const [activeIndex, setActiveIndex] = useState(0);
  const active = ordered[activeIndex] ?? ordered[0];

  if (!active) {
    return (
      <div className="flex aspect-[4/5] items-center justify-center bg-[#dfe4ea] text-sm text-muted-foreground">
        No product images
      </div>
    );
  }

  return (
    <div className="space-y-3">
      <div className="relative aspect-[4/5] overflow-hidden bg-[#dfe4ea]">
        <AnimatePresence mode="wait">
          <motion.div
            key={active.id}
            className="absolute inset-0"
            initial={reduceMotion ? false : { opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={reduceMotion ? undefined : { opacity: 0 }}
            transition={{ duration: 0.28, ease: [0.22, 1, 0.36, 1] }}
          >
            <Image
              src={resolveProductImageSrc(active.image_url)}
              alt={`${productName} photo ${activeIndex + 1}`}
              fill
              priority
              sizes="(max-width: 1024px) 100vw, 50vw"
              className="object-cover"
            />
          </motion.div>
        </AnimatePresence>
      </div>

      {ordered.length > 1 ? (
        <div className="grid grid-cols-4 gap-2 sm:grid-cols-5">
          {ordered.map((image, index) => (
            <button
              key={image.id}
              type="button"
              onClick={() => setActiveIndex(index)}
              aria-label={`Show image ${index + 1}`}
              aria-pressed={index === activeIndex}
              className={[
                "relative aspect-square overflow-hidden border transition-opacity",
                index === activeIndex
                  ? "border-foreground opacity-100"
                  : "border-transparent opacity-70 hover:opacity-100",
              ].join(" ")}
            >
              <Image
                src={resolveProductImageSrc(image.image_url)}
                alt=""
                fill
                sizes="96px"
                className="object-cover"
              />
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}
