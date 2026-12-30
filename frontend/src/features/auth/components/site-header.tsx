"use client";

import { List, MagnifyingGlass, ShoppingCart, User } from "@phosphor-icons/react";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { FormEvent, useEffect, useId, useRef, useState, useTransition } from "react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { CartDrawer, useCartStore } from "@/features/cart";
import { CATALOG_SEARCH_MAX_LENGTH, sanitizeCatalogSearch } from "@/features/catalog/filters";
import { catalogSearchPath } from "@/features/catalog/routes";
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
  const searchParams = useSearchParams();
  const menuID = useId();
  const menuRef = useRef<HTMLDivElement>(null);
  const searchID = useId();
  const [pending, startTransition] = useTransition();
  const [mounted, setMounted] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [query, setQuery] = useState("");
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
    if (pathname === "/catalog") {
      setQuery(sanitizeCatalogSearch(searchParams.get("q") ?? ""));
    }
  }, [pathname, searchParams]);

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

  const onSearch = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    router.push(catalogSearchPath(query));
  };

  return (
    <>
      <header className="sticky top-0 z-30 border-b border-border bg-white">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-3 px-4 py-3.5 sm:px-10">
          <div className="flex items-center justify-between gap-3">
            <Link
              href="/"
              className="shrink-0 font-[family-name:var(--font-display)] text-lg font-bold tracking-tight text-foreground"
            >
              SneakVault
            </Link>

            <nav aria-label="Primary" className="flex min-w-0 items-center gap-1 sm:gap-2">
              <Link href="/catalog" className="hidden sm:inline">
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
                  <div ref={menuRef} className="relative">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      aria-label="Open account menu"
                      aria-expanded={menuOpen}
                      aria-controls={menuID}
                      onClick={() => setMenuOpen((current) => !current)}
                    >
                      <User size={16} weight="bold" />
                      <span className="hidden max-w-[8rem] truncate sm:inline">{user.name}</span>
                      <List size={14} weight="bold" className="sm:hidden" />
                    </Button>
                    {menuOpen ? (
                      <div
                        id={menuID}
                        className="absolute right-0 z-40 mt-2 w-52 overflow-hidden rounded-xl border border-border bg-white py-1 shadow-lg"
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
                        <Link
                          href="/catalog"
                          onClick={closeMenu}
                          className="block px-3 py-2 text-sm hover:bg-muted sm:hidden"
                        >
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

          <form
            action="/catalog"
            method="get"
            role="search"
            className="flex w-full items-center gap-2"
            onSubmit={onSearch}
          >
            <label htmlFor={searchID} className="sr-only">
              Search catalog
            </label>
            <div className="relative min-w-0 flex-1">
              <MagnifyingGlass
                size={16}
                weight="bold"
                className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground"
              />
              <Input
                id={searchID}
                name="q"
                value={query}
                maxLength={CATALOG_SEARCH_MAX_LENGTH}
                placeholder="Search name or brand"
                className="pl-8"
                autoComplete="off"
                onChange={(event) => setQuery(event.target.value)}
              />
            </div>
            <Button type="submit" variant="outline" size="sm">
              Search
            </Button>
          </form>
        </div>
      </header>
      <CartDrawer />
    </>
  );
}
