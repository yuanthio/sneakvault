"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";

import { useAuthStore } from "../store";

type AuthGuardProps = {
  children: ReactNode;
  redirectTo?: string;
};

export function AuthGuard({ children, redirectTo = "/login" }: AuthGuardProps) {
  const router = useRouter();
  const hydrate = useAuthStore((state) => state.hydrate);
  const hydrated = useAuthStore((state) => state.hydrated);
  const accessToken = useAuthStore((state) => state.accessToken);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    hydrate();
  }, [hydrate]);

  useEffect(() => {
    if (!hydrated) {
      return;
    }
    if (!accessToken) {
      const next = encodeURIComponent(
        typeof window !== "undefined" ? window.location.pathname : "/account/addresses",
      );
      router.replace(`${redirectTo}?next=${next}`);
      return;
    }
    setReady(true);
  }, [accessToken, hydrated, redirectTo, router]);

  if (!hydrated || !ready) {
    return (
      <div className="mx-auto flex min-h-[50vh] max-w-lg items-center justify-center px-6">
        <p className="text-sm text-muted-foreground">Checking your session…</p>
      </div>
    );
  }

  return <>{children}</>;
}
