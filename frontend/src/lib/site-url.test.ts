import { describe, expect, it } from "vitest";

import { absoluteSiteUrl, siteOrigin } from "./site-url";

describe("siteOrigin", () => {
  it("keeps only the origin of an http(s) URL", () => {
    expect(siteOrigin("https://shop.example/catalog?x=1")).toBe("https://shop.example");
  });

  it("falls back when the configured URL is missing or unsafe", () => {
    expect(siteOrigin("")).toBe("http://localhost:3000");
    expect(siteOrigin("javascript:alert(1)")).toBe("http://localhost:3000");
    expect(siteOrigin("https://user:pass@shop.example")).toBe("http://localhost:3000");
    expect(siteOrigin("not a url")).toBe("http://localhost:3000");
  });
});

describe("absoluteSiteUrl", () => {
  it("builds a canonical URL from the configured origin", () => {
    expect(absoluteSiteUrl("/catalog", "https://shop.example")).toBe("https://shop.example/catalog");
    expect(absoluteSiteUrl("/products/rim-guard", "https://shop.example")).toBe(
      "https://shop.example/products/rim-guard",
    );
  });

  it("rejects paths that could leave the site origin", () => {
    expect(absoluteSiteUrl("//evil.example", "https://shop.example")).toBe("https://shop.example");
    expect(absoluteSiteUrl("/catalog?brand=Apex", "https://shop.example")).toBe("https://shop.example");
    expect(absoluteSiteUrl("https://evil.example", "https://shop.example")).toBe("https://shop.example");
  });
});
