import Link from "next/link";

import { sizeShortcuts } from "../landing";
import type { Category } from "../types";

const FOCUS_RING =
  "outline-none focus-visible:ring-2 focus-visible:ring-foreground focus-visible:ring-offset-2";

const SHOPPING_STEPS = [
  {
    title: "Pick your size",
    body: "Open a pair and choose an EU size. Each size shows how many units are left.",
  },
  {
    title: "Add to cart",
    body: "Set the quantity and add it to your cart. Your cart stays saved in this browser.",
  },
  {
    title: "Pay at checkout",
    body: "Sign in, choose a shipping address, and pay through Midtrans.",
  },
] as const;

export function LandingSectionHeading({
  id,
  eyebrow,
  title,
}: {
  id: string;
  eyebrow: string;
  title: string;
}) {
  return (
    <div>
      <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">{eyebrow}</p>
      <h2 id={id} className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold tracking-tight">
        {title}
      </h2>
    </div>
  );
}

export function LandingSizeShortcuts() {
  return (
    <section aria-labelledby="landing-sizes" className="space-y-5">
      <div>
        <LandingSectionHeading id="landing-sizes" eyebrow="EU sizes" title="Shop by size" />
        <p className="mt-2 text-sm text-muted-foreground">
          Pick a size to see pairs that have stock in that size.
        </p>
      </div>
      <ul className="grid grid-cols-4 gap-2 sm:grid-cols-8 sm:gap-3">
        {sizeShortcuts().map((shortcut) => (
          <li key={shortcut.size}>
            <Link
              href={shortcut.href}
              aria-label={`Shop size ${shortcut.label}`}
              className={`flex h-14 items-center justify-center border border-border bg-white font-[family-name:var(--font-display)] text-xl font-bold tabular-nums transition-colors hover:border-foreground hover:bg-[var(--sv-accent)] ${FOCUS_RING}`}
            >
              {shortcut.size}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

export function LandingCategories({ categories }: { categories: Category[] }) {
  if (categories.length === 0) {
    return null;
  }
  return (
    <section aria-labelledby="landing-categories" className="space-y-5">
      <LandingSectionHeading id="landing-categories" eyebrow="Categories" title="Shop by fit" />
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {categories.map((category) => (
          <Link
            key={category.id}
            href={`/categories/${encodeURIComponent(category.slug)}`}
            className={`border border-border bg-white px-5 py-4 transition-colors hover:border-foreground ${FOCUS_RING}`}
          >
            <p className="break-words font-[family-name:var(--font-display)] text-xl font-bold">{category.name}</p>
            {category.description ? (
              <p className="mt-2 break-words text-sm text-muted-foreground">{category.description}</p>
            ) : null}
          </Link>
        ))}
      </div>
    </section>
  );
}

export function LandingHowToShop() {
  return (
    <section aria-labelledby="landing-how-to-shop" className="space-y-6">
      <LandingSectionHeading id="landing-how-to-shop" eyebrow="Three steps" title="How to shop" />
      <ol className="grid gap-8 sm:grid-cols-3">
        {SHOPPING_STEPS.map((step, index) => (
          <li key={step.title} className="border-t-2 border-foreground pt-4">
            <span
              aria-hidden="true"
              className="font-[family-name:var(--font-display)] text-4xl font-bold tabular-nums"
            >
              {String(index + 1).padStart(2, "0")}
            </span>
            <h3 className="mt-3 font-[family-name:var(--font-display)] text-xl font-bold tracking-tight">
              {step.title}
            </h3>
            <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{step.body}</p>
          </li>
        ))}
      </ol>
    </section>
  );
}
