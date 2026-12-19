export const MAX_PRODUCT_IMAGE_BYTES = 5 * 1024 * 1024;

const allowedTypes = new Set(["image/jpeg", "image/png", "image/webp"]);

export function validateProductImageFile(file: { type: string; size: number; name: string }): string | null {
  if (!allowedTypes.has(file.type)) {
    return "Image must be JPEG, PNG, or WebP";
  }
  if (file.size > MAX_PRODUCT_IMAGE_BYTES) {
    return "Image exceeds 5MB limit";
  }
  if (file.size <= 0) {
    return "Image file is required";
  }
  return null;
}
