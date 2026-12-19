import { describe, expect, it } from "vitest";

import { validateProductImageFile } from "./image-file";

describe("validateProductImageFile", () => {
  it("accepts a small PNG", () => {
    expect(validateProductImageFile({ type: "image/png", size: 1200, name: "shoe.png" })).toBeNull();
  });

  it("rejects unsupported types and oversized files", () => {
    expect(validateProductImageFile({ type: "text/plain", size: 12, name: "note.txt" })).toMatch(/JPEG/);
    expect(validateProductImageFile({ type: "image/jpeg", size: 5 * 1024 * 1024 + 1, name: "shoe.jpg" })).toMatch(
      /5MB/,
    );
  });
});
