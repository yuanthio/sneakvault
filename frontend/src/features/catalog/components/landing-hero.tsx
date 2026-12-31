import Image from "next/image";
import Link from "next/link";

import { FadeIn } from "@/components/motion/fade-in";
import { buttonVariants } from "@/components/ui/button";
import { formatIDR } from "@/lib/format";

import { IN_STOCK_CATALOG_PATH, productPath, type LandingHero as LandingHeroData } from "../landing";
import { catalogPagePath } from "../routes";
import { productStockStatus } from "../stock";

export function LandingHero({ hero }: { hero: LandingHeroData | null }) {
  return (
    <section className="border-b border-border bg-white">
      <div className="mx-auto grid w-full max-w-6xl gap-10 px-6 py-12 sm:px-10 sm:py-16 lg:grid-cols-2 lg:items-center">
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
            <Link href={catalogPagePath()} className={buttonVariants({ size: "lg" })}>
              Shop catalog
            </Link>
            <Link href={IN_STOCK_CATALOG_PATH} className={buttonVariants({ variant: "outline", size: "lg" })}>
              In-stock pairs
            </Link>
          </div>
        </FadeIn>
        {hero ? <HeroPhoto hero={hero} /> : <HeroFallback />}
      </div>
    </section>
  );
}

// No fade-in here: this photo is the largest element above the fold.
function HeroPhoto({ hero: { product, imageSrc } }: { hero: LandingHeroData }) {
  const stock = productStockStatus(product);
  const priceLabel =
    product.min_price === product.max_price
      ? formatIDR(product.min_price)
      : `${formatIDR(product.min_price)} – ${formatIDR(product.max_price)}`;

  return (
    <Link
      href={productPath(product.slug)}
      className="group block border border-border outline-none transition-colors hover:border-foreground focus-visible:ring-2 focus-visible:ring-foreground focus-visible:ring-offset-2"
    >
      <div className="relative aspect-[4/3] w-full overflow-hidden bg-[#dfe4ea]">
        <Image
          src={imageSrc}
          alt={product.name}
          fill
          priority
          sizes="(max-width: 1024px) 100vw, 520px"
          className="object-cover"
        />
      </div>
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-2 bg-[var(--sv-accent)] px-5 py-4 text-[var(--sv-ink)]">
        <div className="min-w-0">
          <p className="text-[11px] font-semibold uppercase tracking-[0.18em]">
            {product.brand} · {product.category_name}
          </p>
          <p className="mt-1 break-words font-[family-name:var(--font-display)] text-xl font-bold tracking-tight group-hover:underline">
            {product.name}
          </p>
        </div>
        <div className="text-sm">
          <p className="font-semibold">{priceLabel}</p>
          {stock ? (
            <p className={stock.level === "available" ? "tabular-nums" : "font-semibold tabular-nums"}>
              {stock.summary}
            </p>
          ) : null}
        </div>
      </div>
    </Link>
  );
}

function HeroFallback() {
  return (
    <div className="border border-border bg-[var(--sv-accent)] px-5 py-4 text-[var(--sv-ink)] sm:max-w-xs lg:justify-self-end">
      <p className="font-[family-name:var(--font-display)] text-sm font-bold uppercase tracking-[0.16em]">
        Size-true stock
      </p>
      <p className="mt-2 text-sm leading-relaxed text-[var(--sv-ink)]/80">
        Every EU size shows remaining units from the vault — no guesswork at checkout.
      </p>
    </div>
  );
}
