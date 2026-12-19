"use client";

import { List, Storefront } from "@phosphor-icons/react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState, useTransition } from "react";

import { Button, buttonVariants } from "@/components/ui/button";
import { useAuthStore } from "@/features/auth";

import { getAdminPageTitle } from "../nav";

type AdminTopbarProps = {
  menuOpen: boolean;
  onMenuClick: () => void;
};

export function AdminTopbar({ menuOpen, onMenuClick }: AdminTopbarProps) {
  const pathname = usePathname();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [mounted, setMounted] = useState(false);
  const hydrate = useAuthStore((state) => state.hydrate);
  const hydrated = useAuthStore((state) => state.hydrated);
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);
  const title = getAdminPageTitle(pathname);

  useEffect(() => {
    setMounted(true);
    hydrate();
  }, [hydrate]);

  const authReady = mounted && hydrated;

  const onLogout = () => {
    startTransition(async () => {
      await logout();
      router.replace("/login");
    });
  };

  return (
    <header className="sticky top-0 z-30 border-b border-border bg-white">
      <div className="flex items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <div className="flex min-w-0 items-center gap-3">
          <button
            type="button"
            className="inline-flex size-9 items-center justify-center border border-border lg:hidden"
            aria-controls="admin-mobile-nav"
            aria-expanded={menuOpen}
            aria-label={menuOpen ? "Close admin menu" : "Open admin menu"}
            onClick={onMenuClick}
          >
            <List size={18} weight="bold" />
          </button>
          <div className="min-w-0">
            <p className="text-[0.65rem] font-semibold uppercase tracking-[0.2em] text-muted-foreground">
              Admin
            </p>
            <p className="truncate font-[family-name:var(--font-display)] text-lg font-bold tracking-tight">
              {title}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <Link href="/" className={buttonVariants({ variant: "ghost", size: "sm" })}>
            <Storefront size={16} weight="bold" />
            <span className="hidden sm:inline">View store</span>
          </Link>
          {!authReady ? (
            <span className="text-xs text-muted-foreground">…</span>
          ) : (
            <>
              <span className="hidden max-w-[10rem] truncate text-sm text-muted-foreground md:inline">
                {user?.name ?? "Admin"}
              </span>
              <Button type="button" variant="outline" size="sm" onClick={onLogout} disabled={pending}>
                {pending ? "Signing out…" : "Sign out"}
              </Button>
            </>
          )}
        </div>
      </div>
    </header>
  );
}
