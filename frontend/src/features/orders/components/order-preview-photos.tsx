"use client";

import Image from "next/image";

import { resolveProductImageSrc } from "@/lib/product-image";

import { previewImagesFromOrder } from "../preview-images";

type OrderPreviewPhotosProps = {
  images: unknown;
  orderNumber: string;
  className?: string;
};

export function OrderPreviewPhotos({ images, orderNumber, className }: OrderPreviewPhotosProps) {
  const previews = previewImagesFromOrder(images);

  if (previews.length === 0) {
    return (
      <div
        className={`flex h-14 w-12 items-center justify-center bg-[#dfe4ea] px-1 text-center text-[0.65rem] text-muted-foreground ${className ?? ""}`}
      >
        No image
      </div>
    );
  }

  return (
    <div className={`flex -space-x-2 ${className ?? ""}`}>
      {previews.map((src, index) => (
        <div key={`${src}-${index}`} className="relative h-14 w-12 overflow-hidden border border-white bg-[#dfe4ea]">
          <Image
            src={resolveProductImageSrc(src)}
            alt={`${orderNumber} item ${index + 1}`}
            fill
            className="object-cover"
            sizes="48px"
          />
        </div>
      ))}
    </div>
  );
}
