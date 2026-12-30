"use client";

import Image from "next/image";

import { isSafePreviewImageUrl } from "@/features/orders/preview-images";
import { resolveProductImageSrc } from "@/lib/product-image";

type AdminProductThumbProps = {
  src?: string;
  alt: string;
  className?: string;
};

export function AdminProductThumb({ src, alt, className }: AdminProductThumbProps) {
  const trimmed = src?.trim() ?? "";
  const imageSrc = trimmed && isSafePreviewImageUrl(trimmed) ? resolveProductImageSrc(trimmed) : "";

  return (
    <div className={`relative overflow-hidden bg-[#dfe4ea] ${className ?? "h-16 w-14"}`}>
      {imageSrc ? (
        <Image src={imageSrc} alt={alt} fill className="object-cover" sizes="56px" />
      ) : (
        <div className="flex h-full items-center justify-center px-1 text-center text-[0.65rem] text-muted-foreground">
          No image
        </div>
      )}
    </div>
  );
}
