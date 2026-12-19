"use client";

import { ShoppingCart } from "@phosphor-icons/react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, useTransition } from "react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { CartDrawer, useCartStore } from "@/features/cart";

import { useAuthStore } from "../store";

export function SiteHeader() {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [mounted, setMounted] = useState(false);
  const hydrate = useAuthStore((state) => state.hydrate);
  const hydrated = useAuthStore((state) => state.hydrated);
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);
  const openDrawer = useCartStore((state) => state.openDrawer);
  const itemCount = useCartStore((state) => state.itemCount);

  useEffect(() => {
    setMounted(true);
    hydrate();
  }, [hydrate]);

  // Keep auth controls identical on SSR + first client paint to avoid hydration mismatch.
  const authReady = mounted && hydrated;
  const cartCount = mounted ? itemCount() : 0;

  const onLogout = () => {
    startTransition(async () => {
      await logout();
      router.replace("/login");
    });
  };

  return (
    <>
      <header className="sticky top-0 z-30 border-b border-border bg-white">
        <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-6 py-3.5 sm:px-10">
          <Link
            href="/"
            className="font-[family-name:var(--font-display)] text-lg font-extrabold tracking-tight text-foreground"
          >
            SneakVault
          </Link>

          <nav aria-label="Primary" className="flex items-center gap-2 sm:gap-3">
            <Link href="/" className="hidden sm:inline">
              <Button type="button" variant="ghost" size="sm">
                Catalog
              </Button>
            </Link>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={openDrawer}
              aria-label={cartCount > 0 ? `Open cart, ${cartCount} items` : "Open cart"}
              className="relative"
            >
              <ShoppingCart size={16} weight="bold" />
              <span className="hidden sm:inline">Cart</span>
              {cartCount > 0 ? (
                <Badge variant="secondary" className="ml-1 tabular-nums">
                  {cartCount}
                </Badge>
              ) : null}
            </Button>
            {!authReady ? (
              <span className="text-xs text-muted-foreground">…</span>
            ) : user ? (
              <>
                <span className="hidden max-w-[10rem] truncate text-sm text-muted-foreground sm:inline">
                  {user.name}
                </span>
                <Link href="/account/profile">
                  <Button type="button" variant="ghost" size="sm">
                    Profile
                  </Button>
                </Link>
                <Link href="/account/addresses">
                  <Button type="button" variant="ghost" size="sm">
                    Addresses
                  </Button>
                </Link>
                <Link href="/account/orders">
                  <Button type="button" variant="ghost" size="sm">
                    Orders
                  </Button>
                </Link>
                <Link href="/account/wishlist">
                  <Button type="button" variant="ghost" size="sm">
                    Wishlist
                  </Button>
                </Link>
                {user.role === "admin" ? (
                  <Link href="/admin">
                    <Button type="button" variant="ghost" size="sm">
                      Admin
                    </Button>
                  </Link>
                ) : null}
                <Link href="/checkout">
                  <Button type="button" variant="ghost" size="sm">
                    Checkout
                  </Button>
                </Link>
                <Button type="button" variant="outline" size="sm" onClick={onLogout} disabled={pending}>
                  {pending ? "Signing out…" : "Sign out"}
                </Button>
              </>
            ) : (
              <>
                <Link href="/login">
                  <Button type="button" variant="ghost" size="sm">
                    Sign in
                  </Button>
                </Link>
                <Link href="/register">
                  <Button type="button" size="sm">
                    Register
                  </Button>
                </Link>
              </>
            )}
          </nav>
        </div>
      </header>
      <CartDrawer />
    </>
  );
}
