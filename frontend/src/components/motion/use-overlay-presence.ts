"use client";

import { useReducedMotion } from "motion/react";
import { useEffect, useState } from "react";

import { overlayExitDelayMs } from "@/lib/overlay-motion";

export function useOverlayPresence(open: boolean) {
  const reduceMotion = Boolean(useReducedMotion());
  const [mounted, setMounted] = useState(open);

  useEffect(() => {
    if (open) {
      setMounted(true);
      return;
    }

    const delay = overlayExitDelayMs(reduceMotion);
    if (delay === 0) {
      setMounted(false);
      return;
    }

    const timer = window.setTimeout(() => setMounted(false), delay);
    return () => window.clearTimeout(timer);
  }, [open, reduceMotion]);

  return { mounted, reduceMotion };
}
