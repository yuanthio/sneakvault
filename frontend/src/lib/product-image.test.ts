import { describe, expect, it } from "vitest";

import { resolveProductImageSrc } from "./product-image";

describe("resolveProductImageSrc", () => {
  it("rewrites local Silo URLs onto the Next proxy path", () => {
    expect(
      resolveProductImageSrc(
        "http://localhost:9000/sneakvault-products/products/demo.png",
      ),
    ).toBe("/silo-assets/sneakvault-products/products/demo.png");
  });

  it("leaves remote catalog URLs unchanged", () => {
    const unsplash = "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=800";
    expect(resolveProductImageSrc(unsplash)).toBe(unsplash);
  });
});
