import Link from "next/link";

import { FadeIn } from "@/components/motion/fade-in";
import { buttonVariants } from "@/components/ui/button";

import { catalogPagePath } from "../routes";
import { DEFAULT_CATALOG_FILTERS } from "../filters";
import type { Category, ProductListItem } from "../types";
import { ProductCard } from "./product-card";
import { ProductCarousel } from "./product-carousel";

type LandingPageProps = {
  categories: Category[];
  newest: ProductListItem[];
  inStock: ProductListItem[];
};

export function LandingPage({ categories, newest, inStock }: LandingPageProps) {
  return (
    <div className="pb-16">
      <section className="border-b border-border bg-white">
        <div className="mx-auto grid w-full max-w-6xl gap-8 px-6 py-16 sm:px-10 sm:py-20 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)] lg:items-end">
          <FadeIn>
            <p className="text-xs font-semibold uppercase tracking-[0.28em] text-muted-foreground">
              Footwear vault
            </p>
            <h1 className="mt-4 max-w-xl font-[family-name:var(--font-display)] text-5xl font-bold leading-[0.92] tracking-tight sm:text-6xl lg:text-7xl">
              SneakVault
            </h1>
            <p className="mt-5 max-w-md text-base leading-relaxed text-muted-foreground sm:text-lg">
              Running, court, and everyday pairs with live size stock. Open the catalog to filter by
              fit, price, and availability.
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link href={catalogPagePath()} className={buttonVariants()}>
                Shop catalog
              </Link>
              <Link
                href={catalogPagePath({ ...DEFAULT_CATALOG_FILTERS, inStock: true })}
                className={buttonVariants({ variant: "outline" })}
              >
                In-stock pairs
              </Link>
            </div>
          </FadeIn>
          <FadeIn delay={0.05} className="lg:justify-self-end">
            <div className="border border-border bg-[var(--sv-accent)] px-5 py-4 text-[var(--sv-ink)] sm:max-w-xs">
              <p className="font-[family-name:var(--font-display)] text-sm font-bold uppercase tracking-[0.16em]">
                Size-true stock
              </p>
              <p className="mt-2 text-sm leading-relaxed text-[var(--sv-ink)]/80">
                Every EU size shows remaining units from the vault — no guesswork at checkout.
              </p>
            </div>
          </FadeIn>
        </div>
      </section>

      <div className="mx-auto flex w-full max-w-6xl flex-col gap-16 px-6 py-14 sm:px-10">
        {categories.length > 0 ? (
          <section className="space-y-5">
            <div>
              <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
                Categories
              </p>
              <h2 className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tracking-tight">
                Shop by fit
              </h2>
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {categories.map((category) => (
                <Link
                  key={category.id}
                  href={`/categories/${encodeURIComponent(category.slug)}`}
                  className="border border-border bg-white px-5 py-4 transition-colors hover:border-foreground"
                >
                  <p className="font-[family-name:var(--font-display)] text-xl font-bold">{category.name}</p>
                  {category.description ? (
                    <p className="mt-2 text-sm text-muted-foreground">{category.description}</p>
                  ) : null}
                </Link>
              ))}
            </div>
          </section>
        ) : null}

        <ProductCarousel products={newest} />

        <ProductRail
          eyebrow="Just in"
          title="Newest products"
          href={catalogPagePath()}
          products={newest}
          emptyLabel="No products are listed yet."
        />

        <ProductRail
          eyebrow="Ready to ship"
          title="Still in stock"
          href={catalogPagePath({ ...DEFAULT_CATALOG_FILTERS, inStock: true })}
          products={inStock}
          emptyLabel="No pairs currently have size stock."
        />
      </div>
    </div>
  );
}

function ProductRail({
  eyebrow,
  title,
  href,
  products,
  emptyLabel,
}: {
  eyebrow: string;
  title: string;
  href: string;
  products: ProductListItem[];
  emptyLabel: string;
}) {
  return (
    <section className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">{eyebrow}</p>
          <h2 className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tracking-tight">
            {title}
          </h2>
        </div>
        <Link href={href} className="text-sm font-medium underline-offset-4 hover:underline">
          View catalog
        </Link>
      </div>
      {products.length === 0 ? (
        <p className="text-sm text-muted-foreground">{emptyLabel}</p>
      ) : (
        <div className="grid gap-x-6 gap-y-10 sm:grid-cols-2 xl:grid-cols-4">
          {products.map((product, index) => (
            <ProductCard key={product.id} product={product} index={index} />
          ))}
        </div>
      )}
    </section>
  );
}
