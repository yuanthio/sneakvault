import { describe, expect, it } from "vitest";

import { previewImagesFromOrder, productDetailPath } from "./list-media";

describe("previewImagesFromOrder", () => {
  it("keeps at most three trimmed image URLs", () => {
    expect(
      previewImagesFromOrder([
        " https://cdn.example/a.jpg ",
        "",
        "https://cdn.example/b.jpg",
        "https://cdn.example/c.jpg",
        "https://cdn.example/d.jpg",
      ]),
    ).toEqual([
      "https://cdn.example/a.jpg",
      "https://cdn.example/b.jpg",
      "https://cdn.example/c.jpg",
    ]);
  });

  it("ignores non-array and non-string values", () => {
    expect(previewImagesFromOrder(null)).toEqual([]);
    expect(previewImagesFromOrder(["https://cdn.example/a.jpg", 12, { url: "x" }])).toEqual([
      "https://cdn.example/a.jpg",
    ]);
  });

  it("drops duplicate and unsafe preview URLs", () => {
    expect(
      previewImagesFromOrder([
        "https://cdn.example/a.jpg",
        "https://cdn.example/a.jpg",
        "javascript:alert(1)",
        "//evil.example/x.jpg",
        "/silo-assets/products/a.jpg",
        "https://cdn.example/b.jpg",
      ]),
    ).toEqual([
      "https://cdn.example/a.jpg",
      "/silo-assets/products/a.jpg",
      "https://cdn.example/b.jpg",
    ]);
  });
});

describe("productDetailPath", () => {
  it("builds an admin detail path only for UUIDs", () => {
    expect(productDetailPath("11111111-1111-1111-1111-111111111101")).toBe(
      "/admin/products/11111111-1111-1111-1111-111111111101",
    );
  });

  it("rejects unsafe or incomplete identifiers", () => {
    expect(productDetailPath("../admin")).toBeNull();
    expect(productDetailPath("not-a-uuid")).toBeNull();
    expect(productDetailPath(12)).toBeNull();
  });
});
