import { describe, expect, it } from "vitest";
import { formatIDR, formatShoeSize } from "./format";

describe("formatIDR", () => {
  it("formats finite amounts as Indonesian rupiah", () => {
    expect(formatIDR(1_499_000)).toMatch(/1\.499\.000/);
    expect(formatIDR(1_499_000)).toContain("Rp");
  });

  it("falls back to zero for non-finite values", () => {
    expect(formatIDR(Number.NaN)).toMatch(/0/);
    expect(formatIDR(Number.POSITIVE_INFINITY)).toMatch(/0/);
  });
});

describe("formatShoeSize", () => {
  it("prefixes EU", () => {
    expect(formatShoeSize("42")).toBe("EU 42");
  });
});
