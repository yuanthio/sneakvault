import { afterEach, describe, expect, it } from "vitest";

import { catalogMetadata, categoryMetadata, productMetadata } from "./metadata";
import type { Category, ProductDetail } from "./types";

const originalSiteUrl = process.env.NEXT_PUBLIC_SITE_URL;

afterEach(() => {
  if (originalSiteUrl === undefined) {
    delete process.env.NEXT_PUBLIC_SITE_URL;
  } else {
    process.env.NEXT_PUBLIC_SITE_URL = originalSiteUrl;
  }
});

describe("catalog metadata", () => {
  it("uses a filter-free canonical URL from the configured site origin", () => {
    process.env.NEXT_PUBLIC_SITE_URL = "https://shop.example/ignored";
    const metadata = catalogMetadata();
    expect(metadata.alternates?.canonical).toBe("https://shop.example/catalog");
    expect(metadata.openGraph?.url).toBe("https://shop.example/catalog");
    expect(String(metadata.alternates?.canonical)).not.toContain("?");
  });
});

describe("product metadata", () => {
  const product = {
    name: "Rim Guard",
    slug: "rim-guard",
    description: "High-cut basketball shoe with ankle support for rebounding and cuts.",
    images: [
      { id: "1", image_url: "javascript:alert(1)", is_primary: true, sort_order: 0 },
      { id: "2", image_url: "http://localhost:9000/sneakvault-products/rim.jpg", is_primary: false, sort_order: 1 },
    ],
  } as ProductDetail;

  it("publishes the product path and a safe Open Graph image", () => {
    process.env.NEXT_PUBLIC_SITE_URL = "https://shop.example";
    const metadata = productMetadata(product);
    expect(metadata.alternates?.canonical).toBe("https://shop.example/products/rim-guard");
    expect(metadata.openGraph?.images).toEqual([
      { url: "https://shop.example/silo-assets/sneakvault-products/rim.jpg", alt: "Rim Guard" },
    ]);
  });

  it("keeps a local image query string on the configured origin", () => {
    process.env.NEXT_PUBLIC_SITE_URL = "https://shop.example";
    const metadata = productMetadata({
      ...product,
      images: [
        {
          id: "1",
          image_url: "http://localhost:9000/sneakvault-products/rim.jpg?v=2",
          is_primary: true,
          sort_order: 0,
        },
      ],
    });
    expect(metadata.openGraph?.images).toEqual([
      { url: "https://shop.example/silo-assets/sneakvault-products/rim.jpg?v=2", alt: "Rim Guard" },
    ]);
  });

  it("omits images that are not http(s)", () => {
    process.env.NEXT_PUBLIC_SITE_URL = "https://shop.example";
    const metadata = productMetadata({
      ...product,
      images: [{ id: "1", image_url: "javascript:alert(1)", is_primary: true, sort_order: 0 }],
    });
    expect(metadata.openGraph?.images).toBeUndefined();
  });
});

describe("category metadata", () => {
  it("canonicalizes the category path without query filters", () => {
    process.env.NEXT_PUBLIC_SITE_URL = "https://shop.example";
    const category = { name: "Running", slug: "running", description: "Daily trainers." } as Category;
    expect(categoryMetadata(category).alternates?.canonical).toBe("https://shop.example/categories/running");
  });
});
