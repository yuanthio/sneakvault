import { describe, expect, it } from "vitest";

import {
  OVERLAY_EXIT_MS,
  overlayExitDelayMs,
  overlayMotionClass,
  shouldKeepOverlayMounted,
} from "./overlay-motion";

describe("overlay motion helpers", () => {
  it("skips the exit delay when the user prefers reduced motion", () => {
    expect(overlayExitDelayMs(true)).toBe(0);
    expect(overlayExitDelayMs(false)).toBe(OVERLAY_EXIT_MS);
  });

  it("keeps a closing overlay mounted until the exit animation finishes", () => {
    expect(shouldKeepOverlayMounted(true, false)).toBe(true);
    expect(shouldKeepOverlayMounted(false, true)).toBe(true);
    expect(shouldKeepOverlayMounted(false, false)).toBe(false);
  });

  it("uses enter and exit motion classes only when motion is allowed", () => {
    expect(overlayMotionClass(true, false)).toContain("animate-in");
    expect(overlayMotionClass(false, false)).toContain("animate-out");
    expect(overlayMotionClass(false, false)).toContain("pointer-events-none");
    expect(overlayMotionClass(true, true)).toBe("");
    expect(overlayMotionClass(false, true)).toBe("pointer-events-none");
  });
});
