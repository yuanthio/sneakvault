import Link from "next/link";

import { fetchCategories } from "@/features/catalog/server";
import { storeCategories } from "@/features/catalog/store-categories";
import type { Category } from "@/features/catalog/types";

export async function SiteFooter() {
  let categories: Category[] = [];
  try {
    categories = storeCategories(await fetchCategories());
  } catch {
    categories = [];
  }

  return (
    <footer className="mt-auto border-t border-border bg-white">
      <div className="mx-auto grid w-full max-w-6xl gap-8 px-6 py-10 sm:grid-cols-3 sm:px-10">
        <div>
          <p className="font-[family-name:var(--font-display)] text-lg font-bold tracking-tight">SneakVault</p>
          <p className="mt-2 max-w-xs text-sm leading-relaxed text-muted-foreground">
            Footwear with live size stock. Browse newest pairs and sizes that are still available.
          </p>
        </div>
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">Shop</p>
          <ul className="mt-3 space-y-2 text-sm">
            <li>
              <Link href="/catalog" className="hover:underline underline-offset-4">
                Catalog
              </Link>
            </li>
            <li>
              <Link href="/catalog?in_stock=true" className="hover:underline underline-offset-4">
                In-stock pairs
              </Link>
            </li>
            {categories.slice(0, 6).map((category) => (
              <li key={category.id}>
                <Link
                  href={`/categories/${encodeURIComponent(category.slug)}`}
                  className="hover:underline underline-offset-4"
                >
                  {category.name}
                </Link>
              </li>
            ))}
          </ul>
        </div>
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">Account</p>
          <ul className="mt-3 space-y-2 text-sm">
            <li>
              <Link href="/login" className="hover:underline underline-offset-4">
                Sign in
              </Link>
            </li>
            <li>
              <Link href="/register" className="hover:underline underline-offset-4">
                Register
              </Link>
            </li>
            <li>
              <Link href="/account/orders" className="hover:underline underline-offset-4">
                Orders
              </Link>
            </li>
            <li>
              <Link href="/account/wishlist" className="hover:underline underline-offset-4">
                Wishlist
              </Link>
            </li>
          </ul>
        </div>
      </div>
    </footer>
  );
}
