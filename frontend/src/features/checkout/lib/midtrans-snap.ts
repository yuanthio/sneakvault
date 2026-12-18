declare global {
  interface Window {
    snap?: {
      pay: (
        snapToken: string,
        options?: {
          onSuccess?: (result: unknown) => void;
          onPending?: (result: unknown) => void;
          onError?: (result: unknown) => void;
          onClose?: () => void;
        },
      ) => void;
    };
  }
}

const SCRIPT_ID = "sneakvault-midtrans-snap";

function snapScriptUrl(): string {
  return (
    process.env.NEXT_PUBLIC_MIDTRANS_SNAP_URL ??
    "https://app.sandbox.midtrans.com/snap/snap.js"
  );
}

function snapClientKey(): string {
  return process.env.NEXT_PUBLIC_MIDTRANS_CLIENT_KEY ?? "";
}

/** Loads Midtrans Snap sandbox script once (client-only). */
export function loadMidtransSnap(): Promise<void> {
  if (typeof window === "undefined") {
    return Promise.reject(new Error("Midtrans Snap can only load in the browser"));
  }

  const clientKey = snapClientKey();
  if (!clientKey) {
    return Promise.reject(new Error("NEXT_PUBLIC_MIDTRANS_CLIENT_KEY is not configured"));
  }

  if (window.snap) {
    return Promise.resolve();
  }

  const existing = document.getElementById(SCRIPT_ID) as HTMLScriptElement | null;
  if (existing) {
    return new Promise((resolve, reject) => {
      existing.addEventListener("load", () => resolve(), { once: true });
      existing.addEventListener("error", () => reject(new Error("Failed to load Midtrans Snap")), {
        once: true,
      });
    });
  }

  return new Promise((resolve, reject) => {
    const script = document.createElement("script");
    script.id = SCRIPT_ID;
    script.src = snapScriptUrl();
    script.async = true;
    script.setAttribute("data-client-key", clientKey);
    script.onload = () => resolve();
    script.onerror = () => reject(new Error("Failed to load Midtrans Snap"));
    document.body.appendChild(script);
  });
}

export async function payWithSnap(
  snapToken: string,
  callbacks?: Parameters<NonNullable<Window["snap"]>["pay"]>[1],
): Promise<void> {
  await loadMidtransSnap();
  if (!window.snap) {
    throw new Error("Midtrans Snap is unavailable");
  }
  window.snap.pay(snapToken, callbacks);
}
