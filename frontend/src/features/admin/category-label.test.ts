import { describe, expect, it } from "vitest";

import { selectedCategoryLabel } from "./category-label";

const categories = [
  { id: "11111111-1111-1111-1111-111111111101", name: "Running" },
  { id: "11111111-1111-1111-1111-111111111102", name: "Basketball" },
];

describe("selectedCategoryLabel", () => {
  it("returns the category name for a selected id", () => {
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111102", categories)).toBe("Basketball");
  });

  it("returns null when nothing is selected or the id is unknown", () => {
    expect(selectedCategoryLabel("", categories)).toBeNull();
    expect(selectedCategoryLabel("   ", categories)).toBeNull();
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111199", categories)).toBeNull();
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111101", undefined)).toBeNull();
  });
});
