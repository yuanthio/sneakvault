"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";

import { AuthGuard, useAuthStore } from "@/features/auth";

type AdminGuardProps = {
  children: ReactNode;
};

export function AdminGuard({ children }: AdminGuardProps) {
  return (
    <AuthGuard redirectTo="/login">
      <AdminRoleGate>{children}</AdminRoleGate>
    </AuthGuard>
  );
}

function AdminRoleGate({ children }: { children: ReactNode }) {
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const [allowed, setAllowed] = useState(false);

  useEffect(() => {
    if (!user) {
      return;
    }
    if (user.role !== "admin") {
      router.replace("/");
      return;
    }
    setAllowed(true);
  }, [router, user]);

  if (!allowed) {
    return (
      <div className="mx-auto flex min-h-[50vh] max-w-lg items-center justify-center px-6">
        <p className="text-sm text-muted-foreground">Checking admin access…</p>
      </div>
    );
  }

  return <>{children}</>;
}
