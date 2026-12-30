import Link from "next/link";

import { IN_STOCK_CATALOG_PATH, buildLandingContent } from "../landing";
import { catalogPagePath } from "../routes";
import type { Category, ProductListItem } from "../types";
import { LandingHero } from "./landing-hero";
import {
  LandingCategories,
  LandingHowToShop,
  LandingSectionHeading,
  LandingSizeShortcuts,
} from "./landing-sections";
import { ProductCard } from "./product-card";
import { ProductCarousel } from "./product-carousel";

type LandingPageProps = {
  categories: Category[];
  newest: ProductListItem[];
  inStock: ProductListItem[];
};

export function LandingPage({ categories, newest, inStock }: LandingPageProps) {
  const content = buildLandingContent({ categories, newest, inStock });

  return (
    <div className="pb-16">
      <LandingHero hero={content.hero} />

      <div className="mx-auto flex w-full max-w-6xl flex-col gap-16 px-6 py-14 sm:px-10">
        <LandingSizeShortcuts />
        <LandingCategories categories={content.categories} />

        <ProductCarousel products={content.carousel} />

        <ProductRail
          id="landing-newest"
          eyebrow="Just in"
          title="Newest products"
          href={catalogPagePath()}
          products={content.newest}
          emptyLabel="No products are listed yet."
        />

        <ProductRail
          id="landing-in-stock"
          eyebrow="Ready to ship"
          title="Still in stock"
          href={IN_STOCK_CATALOG_PATH}
          products={content.inStock}
          emptyLabel={content.inStockEmptyLabel}
        />

        <LandingHowToShop />
      </div>
    </div>
  );
}

function ProductRail({
  id,
  eyebrow,
  title,
  href,
  products,
  emptyLabel,
}: {
  id: string;
  eyebrow: string;
  title: string;
  href: string;
  products: ProductListItem[];
  emptyLabel: string;
}) {
  return (
    <section aria-labelledby={id} className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <LandingSectionHeading id={id} eyebrow={eyebrow} title={title} />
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
