"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const ACCOUNT_NAV = [
  { href: "/account/profile", label: "Profile" },
  { href: "/account/addresses", label: "Addresses" },
  { href: "/account/orders", label: "Orders" },
  { href: "/account/wishlist", label: "Wishlist" },
  { href: "/account/notifications", label: "Notifications" },
] as const;

function isActive(pathname: string, href: string): boolean {
  if (href === "/account/orders") {
    return pathname === href || pathname.startsWith(`${href}/`);
  }
  return pathname === href;
}

export function AccountNav() {
  const pathname = usePathname();

  return (
    <nav aria-label="Account" className="border-b border-border bg-white">
      <div className="mx-auto flex w-full max-w-6xl gap-1 overflow-x-auto px-6 py-3 sm:px-10">
        {ACCOUNT_NAV.map((item) => {
          const active = isActive(pathname, item.href);
          return (
            <Link
              key={item.href}
              href={item.href}
              aria-current={active ? "page" : undefined}
              className={`shrink-0 rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${
                active ? "bg-foreground text-primary-foreground" : "text-muted-foreground hover:bg-muted hover:text-foreground"
              }`}
            >
              {item.label}
            </Link>
          );
        })}
      </div>
    </nav>
  );
}
