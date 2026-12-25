export function formatAverageRating(value: number): string {
  if (!Number.isFinite(value) || value <= 0) {
    return "0.0";
  }
  return (Math.round(value * 10) / 10).toFixed(1);
}

export function reviewCountLabel(count: number): string {
  if (!Number.isFinite(count) || count <= 0) {
    return "No reviews yet";
  }
  return count === 1 ? "1 review" : `${count} reviews`;
}

export function isReviewRating(value: number): boolean {
  return Number.isInteger(value) && value >= 1 && value <= 5;
}
