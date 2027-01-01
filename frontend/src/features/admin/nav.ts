export type AdminNavItem = {
  href: string;
  label: string;
};

export const ADMIN_NAV_ITEMS: AdminNavItem[] = [
  { href: "/admin", label: "Overview" },
  { href: "/admin/categories", label: "Categories" },
  { href: "/admin/products", label: "Products" },
  { href: "/admin/orders", label: "Orders" },
  { href: "/admin/returns", label: "Returns" },
  { href: "/admin/shipping", label: "Shipping" },
  { href: "/admin/coupons", label: "Coupons" },
  { href: "/admin/reviews", label: "Reviews" },
  { href: "/admin/reports", label: "Reports" },
];

export function isAdminNavActive(pathname: string, href: string): boolean {
  if (href === "/admin") {
    return pathname === "/admin";
  }
  return pathname === href || pathname.startsWith(`${href}/`);
}

export function getAdminPageTitle(pathname: string): string {
  if (pathname === "/admin") {
    return "Overview";
  }
  if (pathname === "/admin/categories" || pathname.startsWith("/admin/categories/")) {
    return "Categories";
  }
  if (pathname.startsWith("/admin/products/")) {
    return "Product";
  }
  if (pathname === "/admin/products") {
    return "Products";
  }
  if (pathname.startsWith("/admin/orders/")) {
    return "Order";
  }
  if (pathname === "/admin/orders") {
    return "Orders";
  }
  if (pathname === "/admin/returns" || pathname.startsWith("/admin/returns/")) {
    return "Returns";
  }
  if (pathname === "/admin/shipping" || pathname.startsWith("/admin/shipping/")) {
    return "Shipping";
  }
  if (pathname === "/admin/coupons" || pathname.startsWith("/admin/coupons/")) {
    return "Coupons";
  }
  if (pathname === "/admin/reviews" || pathname.startsWith("/admin/reviews/")) {
    return "Reviews";
  }
  if (pathname === "/admin/reports" || pathname.startsWith("/admin/reports/")) {
    return "Reports";
  }
  return "Admin";
}
