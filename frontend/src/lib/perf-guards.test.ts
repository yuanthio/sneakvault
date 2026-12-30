import { readFileSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

const frontendRoot = join(process.cwd(), "src");

function walk(dir: string, files: string[] = []): string[] {
  for (const entry of readdirSync(dir)) {
    const full = join(dir, entry);
    if (statSync(full).isDirectory()) {
      walk(full, files);
    } else if (/\.(tsx|ts|jsx|js)$/.test(entry)) {
      files.push(full);
    }
  }
  return files;
}

describe("frontend performance / security guards", () => {
  it("avoids dangerouslySetInnerHTML", () => {
    // Split the needle so this test file itself is not a false positive.
    const needle = ["dangerously", "SetInnerHTML"].join("");
    const offenders = walk(frontendRoot).filter((file) => {
      if (file.endsWith(".test.ts") || file.endsWith(".test.tsx")) {
        return false;
      }
      return readFileSync(file, "utf8").includes(needle);
    });
    expect(offenders).toEqual([]);
  }, 15_000);

  it("keeps catalog app routes as Server Components (no use client)", () => {
    const pages = [
      join(frontendRoot, "app/(site)/page.tsx"),
      join(frontendRoot, "app/(site)/catalog/page.tsx"),
      join(frontendRoot, "app/(site)/products/[slug]/page.tsx"),
      join(frontendRoot, "app/(site)/categories/[slug]/page.tsx"),
    ];
    for (const page of pages) {
      const source = readFileSync(page, "utf8");
      expect(source.includes("'use client'") || source.includes('"use client"')).toBe(false);
    }
  });

  it("uses next/image for product imagery surfaces", () => {
    const required = [
      join(frontendRoot, "features/catalog/components/product-card.tsx"),
      join(frontendRoot, "features/catalog/components/product-gallery.tsx"),
      join(frontendRoot, "features/catalog/components/product-carousel.tsx"),
    ];
    for (const file of required) {
      const source = readFileSync(file, "utf8");
      expect(source).toContain('from "next/image"');
    }
  });
});
