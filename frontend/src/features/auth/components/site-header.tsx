"use client";

import { List, ShoppingCart, User } from "@phosphor-icons/react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useId, useRef, useState, useTransition } from "react";

import { useOverlayPresence } from "@/components/motion/use-overlay-presence";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { overlayMotionClass, shouldKeepOverlayMounted } from "@/lib/overlay-motion";
import { cn } from "@/lib/utils";
import { CartDrawer, useCartStore } from "@/features/cart";
import { HeaderSearch } from "@/features/catalog/components/header-search";
import { NotificationBell } from "@/features/notification";

import { useAuthStore } from "../store";

const ACCOUNT_LINKS = [
  { href: "/account/profile", label: "Profile" },
  { href: "/account/addresses", label: "Addresses" },
  { href: "/account/orders", label: "Orders" },
  { href: "/account/wishlist", label: "Wishlist" },
  { href: "/account/notifications", label: "Notifications" },
] as const;

export function SiteHeader() {
  const router = useRouter();
  const pathname = usePathname();
  const menuID = useId();
  const menuRef = useRef<HTMLDivElement>(null);
  const [pending, startTransition] = useTransition();
  const [mounted, setMounted] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const { mounted: menuMounted, reduceMotion: menuReduceMotion } = useOverlayPresence(menuOpen);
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

  const onCatalog = pathname === "/catalog";

  return (
    <>
      <header className="sticky top-0 z-30 border-b border-border bg-white">
        {/* One search field serves every width so focus and text survive a resize. */}
        <nav
          aria-label="Primary"
          className="mx-auto grid w-full max-w-6xl grid-cols-[auto_minmax(0,1fr)] items-center gap-x-2 gap-y-2.5 px-4 sm:gap-x-3 py-3 sm:px-10 md:grid-cols-[auto_minmax(0,1fr)_auto] md:gap-x-4 lg:grid-cols-[minmax(max-content,1fr)_minmax(0,24rem)_minmax(max-content,1fr)] lg:gap-x-6"
        >
          <div className="flex items-center gap-4">
            <Link
              href="/"
              className="shrink-0 font-[family-name:var(--font-display)] text-lg font-bold tracking-tight text-foreground"
            >
              SneakVault
            </Link>
            <Link
              href="/catalog"
              aria-current={onCatalog ? "page" : undefined}
              className={cn(
                buttonVariants({ variant: "ghost" }),
                "hidden md:inline-flex aria-[current=page]:bg-muted",
              )}
            >
              Catalog
            </Link>
          </div>

          <div className="order-last col-span-2 flex min-w-0 items-center gap-2 md:order-none md:col-span-1 md:justify-center">
            <HeaderSearch className="w-full flex-1 md:max-w-sm" />
            <Link
              href="/catalog"
              aria-current={onCatalog ? "page" : undefined}
              className={cn(
                buttonVariants({ variant: "outline", size: "lg" }),
                "px-3 md:hidden aria-[current=page]:bg-muted",
              )}
            >
              Catalog
            </Link>
          </div>

          <div className="flex min-w-0 items-center justify-end gap-0.5 sm:gap-1.5">
            <Button
              type="button"
              variant="ghost"
              onClick={openDrawer}
              aria-label={cartCount > 0 ? `Open cart, ${cartCount} items` : "Open cart"}
              className="px-2 sm:px-2.5"
            >
              <ShoppingCart size={16} weight="bold" />
              <span className="hidden sm:inline">Cart</span>
              {cartCount > 0 ? (
                <Badge variant="secondary" className="tabular-nums sm:ml-0.5">
                  {cartCount}
                </Badge>
              ) : null}
            </Button>
            {!authReady ? (
              <span className="text-xs text-muted-foreground">…</span>
            ) : user ? (
              <>
                <NotificationBell />
                <div ref={menuRef} className="px-2 sm:px-2.5">
                  <Button
                    type="button"
                    variant="ghost"
                    aria-label="Open account menu"
                    className="px-2 sm:px-2.5"
                    aria-expanded={menuOpen}
                    aria-controls={menuID}
                    onClick={() => setMenuOpen((current) => !current)}
                  >
                    <User size={16} weight="bold" />
                    <span className="hidden max-w-[8rem] truncate lg:inline">{user.name}</span>
                    <List size={14} weight="bold" className="lg:hidden" />
                  </Button>
                  {shouldKeepOverlayMounted(menuOpen, menuMounted) ? (
                    <div
                      id={menuID}
                      data-slot="header-overlay"
                      data-state={menuOpen ? "open" : "closed"}
                      aria-hidden={!menuOpen}
                      inert={!menuOpen}
                      className={`absolute right-0 z-40 mt-2 w-52 overflow-hidden rounded-xl border border-border bg-white py-1 shadow-lg ${overlayMotionClass(menuOpen, menuReduceMotion)}`}
                    >
                      <p className="truncate px-3 py-2 text-xs text-muted-foreground">{user.name}</p>
                      {ACCOUNT_LINKS.map((item) => (
                        <Link
                          key={item.href}
                          href={item.href}
                          onClick={closeMenu}
                          className="block px-3 py-2 text-sm hover:bg-muted"
                        >
                          {item.label}
                        </Link>
                      ))}
                      {user.role === "admin" ? (
                        <Link
                          href="/admin"
                          onClick={closeMenu}
                          className="block px-3 py-2 text-sm hover:bg-muted"
                        >
                          Admin
                        </Link>
                      ) : null}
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
                <Link href="/login" className={cn(buttonVariants({ variant: "ghost" }), "px-2 sm:px-2.5")}>
                  Sign in
                </Link>
                <Link href="/register" className={cn(buttonVariants(), "px-2 sm:px-2.5")}>
                  Register
                </Link>
              </>
            )}
          </div>
        </nav>
      </header>
      <CartDrawer />
    </>
  );
}
