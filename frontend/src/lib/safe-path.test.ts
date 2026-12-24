import { describe, expect, it } from "vitest";

import { safeInternalPath } from "./safe-path";

describe("safeInternalPath", () => {
  it("accepts in-app paths", () => {
    expect(safeInternalPath("/account/addresses")).toBe("/account/addresses");
    expect(safeInternalPath("/checkout?step=1")).toBe("/checkout?step=1");
  });

  it("rejects protocol-relative and external targets", () => {
    expect(safeInternalPath("//evil.example")).toBeNull();
    expect(safeInternalPath("/\\evil.example")).toBeNull();
    expect(safeInternalPath("https://evil.example")).toBeNull();
    expect(safeInternalPath("/redirect?to=https://evil.example")).toBeNull();
    expect(safeInternalPath("account/addresses")).toBeNull();
    expect(safeInternalPath("")).toBeNull();
    expect(safeInternalPath(null)).toBeNull();
  });
});
