"use client";

import {
  ArrowUUpLeft,
  ChartBar,
  ChatTeardropText,
  Package,
  Receipt,
  SquaresFour,
  Tag,
  Ticket,
  Truck,
  X,
} from "@phosphor-icons/react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { cn } from "@/lib/utils";

import { ADMIN_NAV_ITEMS, isAdminNavActive } from "../nav";

const NAV_ICONS = {
  "/admin": SquaresFour,
  "/admin/categories": Tag,
  "/admin/products": Package,
  "/admin/orders": Receipt,
  "/admin/returns": ArrowUUpLeft,
  "/admin/shipping": Truck,
  "/admin/coupons": Ticket,
  "/admin/reviews": ChatTeardropText,
  "/admin/reports": ChartBar,
} as const;

type AdminSidebarProps = {
  mobileOpen: boolean;
  onMobileClose: () => void;
};

export function AdminSidebar({ mobileOpen, onMobileClose }: AdminSidebarProps) {
  const pathname = usePathname();

  return (
    <>
      <aside className="hidden h-screen w-64 shrink-0 flex-col border-r border-white/10 bg-[var(--sv-ink)] text-white lg:sticky lg:top-0 lg:flex">
        <AdminSidebarBody pathname={pathname} />
      </aside>

      {mobileOpen ? (
        <div className="fixed inset-0 z-40 lg:hidden">
          <button
            type="button"
            aria-label="Close admin menu"
            className="absolute inset-0 bg-black/50"
            onClick={onMobileClose}
          />
          <aside
            id="admin-mobile-nav"
            className="relative z-10 flex h-full w-72 flex-col bg-[var(--sv-ink)] text-white shadow-xl"
          >
            <div className="flex items-center justify-end px-4 pt-4">
              <button
                type="button"
                aria-label="Close admin menu"
                className="inline-flex size-9 items-center justify-center text-white/80 hover:text-white"
                onClick={onMobileClose}
              >
                <X size={20} weight="bold" />
              </button>
            </div>
            <AdminSidebarBody pathname={pathname} onNavigate={onMobileClose} />
          </aside>
        </div>
      ) : null}
    </>
  );
}

type AdminSidebarBodyProps = {
  pathname: string;
  onNavigate?: () => void;
};

function AdminSidebarBody({ pathname, onNavigate }: AdminSidebarBodyProps) {
  return (
    <div className="flex h-full flex-col px-4 py-6">
      <Link href="/admin" className="px-2" onClick={onNavigate}>
        <p className="font-[family-name:var(--font-display)] text-xl font-bold tracking-tight">
          SneakVault
        </p>
        <p className="mt-1 text-[0.7rem] font-semibold uppercase tracking-[0.22em] text-[var(--sv-accent)]">
          Control
        </p>
      </Link>

      <nav aria-label="Admin" className="mt-10 flex flex-1 flex-col gap-1">
        {ADMIN_NAV_ITEMS.map((item) => {
          const Icon = NAV_ICONS[item.href as keyof typeof NAV_ICONS];
          const active = isAdminNavActive(pathname, item.href);
          return (
            <Link
              key={item.href}
              href={item.href}
              aria-current={active ? "page" : undefined}
              onClick={onNavigate}
              className={cn(
                "flex items-center gap-3 px-3 py-2.5 text-sm font-medium transition-colors",
                active
                  ? "bg-[var(--sv-accent)] text-[var(--sv-ink)]"
                  : "text-white/75 hover:bg-white/10 hover:text-white",
              )}
            >
              <Icon size={18} weight={active ? "fill" : "bold"} />
              {item.label}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
