const idrFormatter = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
});

/** Formats integer IDR amounts (backend stores minor units as whole rupiah). */
export function formatIDR(amount: number): string {
  if (!Number.isFinite(amount)) {
    return idrFormatter.format(0);
  }
  return idrFormatter.format(amount);
}

export function formatShoeSize(size: string): string {
  return `EU ${size}`;
}
