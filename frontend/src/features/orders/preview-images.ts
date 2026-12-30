export const MAX_ORDER_PREVIEW_IMAGES = 3;

export function isSafePreviewImageUrl(url: string): boolean {
  if (url.startsWith("/") && !url.startsWith("//")) {
    return true;
  }

  try {
    const parsed = new URL(url);
    return parsed.protocol === "https:" || parsed.protocol === "http:";
  } catch {
    return false;
  }
}

export function previewImagesFromOrder(value: unknown): string[] {
  if (!Array.isArray(value)) {
    return [];
  }

  const images: string[] = [];
  const seen = new Set<string>();
  for (const item of value) {
    if (typeof item !== "string") {
      continue;
    }
    const url = item.trim();
    if (!url || !isSafePreviewImageUrl(url) || seen.has(url)) {
      continue;
    }
    seen.add(url);
    images.push(url);
    if (images.length === MAX_ORDER_PREVIEW_IMAGES) {
      break;
    }
  }
  return images;
}
