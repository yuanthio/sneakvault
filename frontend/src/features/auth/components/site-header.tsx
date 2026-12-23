"use client";

import { List, ShoppingCart } from "@phosphor-icons/react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useId, useRef, useState, useTransition } from "react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { CartDrawer, useCartStore } from "@/features/cart";
import { NotificationBell } from "@/features/notification";

import { useAuthStore } from "../store";

export function SiteHeader() {
  const router = useRouter();
  const menuID = useId();
  const menuRef = useRef<HTMLDivElement>(null);
  const [pending, startTransition] = useTransition();
  const [mounted, setMounted] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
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

  useEffect(() => {
    if (!menuOpen) {
      return;
    }
    const onPointerDown = (event: PointerEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setMenuOpen(false);
      }
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);

  // Keep auth controls identical on SSR + first client paint to avoid hydration mismatch.
  const authReady = mounted && hydrated;
  const cartCount = mounted ? itemCount() : 0;

  const onLogout = () => {
    setMenuOpen(false);
    startTransition(async () => {
      await logout();
      router.replace("/login");
    });
  };

  const closeMenu = () => setMenuOpen(false);

  return (
    <>
      <header className="sticky top-0 z-30 border-b border-border bg-white">
        <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-3 px-4 py-3.5 sm:px-10">
          <Link
            href="/"
            className="shrink-0 font-[family-name:var(--font-display)] text-lg font-extrabold tracking-tight text-foreground"
          >
            SneakVault
          </Link>

          <nav aria-label="Primary" className="flex min-w-0 items-center gap-1 sm:gap-2">
            <Link href="/" className="hidden lg:inline">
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
                <NotificationBell />
                <div className="hidden items-center gap-1 lg:flex lg:gap-2">
                  <span className="max-w-[10rem] truncate text-sm text-muted-foreground">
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
                </div>
                <div ref={menuRef} className="relative lg:hidden">
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Open account menu"
                    aria-expanded={menuOpen}
                    aria-controls={menuID}
                    onClick={() => setMenuOpen((current) => !current)}
                  >
                    <List size={16} weight="bold" />
                  </Button>
                  {menuOpen ? (
                    <div
                      id={menuID}
                      className="absolute right-0 z-40 mt-2 w-48 overflow-hidden rounded-xl border border-border bg-white py-1 shadow-lg"
                    >
                      <p className="truncate px-3 py-2 text-xs text-muted-foreground">{user.name}</p>
                      <Link href="/account/profile" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Profile
                      </Link>
                      <Link href="/account/addresses" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Addresses
                      </Link>
                      <Link href="/account/orders" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Orders
                      </Link>
                      <Link href="/account/notifications" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Notifications
                      </Link>
                      <Link href="/account/wishlist" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Wishlist
                      </Link>
                      {user.role === "admin" ? (
                        <Link href="/admin" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                          Admin
                        </Link>
                      ) : null}
                      <Link href="/checkout" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Checkout
                      </Link>
                      <Link href="/" onClick={closeMenu} className="block px-3 py-2 text-sm hover:bg-muted">
                        Catalog
                      </Link>
                      <button
                        type="button"
                        className="block w-full px-3 py-2 text-left text-sm hover:bg-muted"
                        onClick={onLogout}
                        disabled={pending}
                      >
                        {pending ? "Signing out…" : "Sign out"}
                      </button>
                    </div>
                  ) : null}
                </div>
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
