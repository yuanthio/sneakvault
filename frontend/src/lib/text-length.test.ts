import { describe, expect, it } from "vitest";

import { unicodeLength } from "./text-length";

describe("unicodeLength", () => {
  it("counts ASCII characters", () => {
    expect(unicodeLength("Court Classic Low")).toBe(17);
  });

  it("counts emoji as one character each", () => {
    expect("😀😀".length).toBe(4);
    expect(unicodeLength("😀😀")).toBe(2);
  });
});
