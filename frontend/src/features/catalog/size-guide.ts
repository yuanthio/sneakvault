import { SHOE_SIZES } from "./filters";

export type SizeGuideRow = {
  eu: string;
  footCm: string;
};

// Approximate adult foot length for the EU sizes this store sells.
// Individual lasts differ, so the chart is a guide rather than a fit guarantee.
export const EU_SIZE_GUIDE: SizeGuideRow[] = [
  { eu: "38", footCm: "24.0" },
  { eu: "39", footCm: "24.5" },
  { eu: "40", footCm: "25.5" },
  { eu: "41", footCm: "26.0" },
  { eu: "42", footCm: "27.0" },
  { eu: "43", footCm: "27.5" },
  { eu: "44", footCm: "28.5" },
  { eu: "45", footCm: "29.0" },
];

export function sizeGuideRows(): SizeGuideRow[] {
  return EU_SIZE_GUIDE.filter((row) => (SHOE_SIZES as readonly string[]).includes(row.eu));
}
