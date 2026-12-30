export const OVERLAY_EXIT_MS = 150;

export function overlayExitDelayMs(reduceMotion: boolean): number {
  return reduceMotion ? 0 : OVERLAY_EXIT_MS;
}

export function shouldKeepOverlayMounted(open: boolean, mounted: boolean): boolean {
  return open || mounted;
}

export function overlayMotionClass(open: boolean, reduceMotion: boolean): string {
  if (reduceMotion) {
    return open ? "" : "pointer-events-none";
  }

  if (open) {
    return "origin-top-right animate-in fade-in-0 zoom-in-95 slide-in-from-top-1 duration-150";
  }

  return "origin-top-right animate-out fade-out-0 zoom-out-95 slide-out-to-top-1 duration-150 pointer-events-none";
}
