import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";

export default function SiteNotFound() {
  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-20 sm:px-10">
      <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">404</p>
      <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight sm:text-5xl">
        Page not found
      </h1>
      <p className="mt-3 max-w-prose text-base text-muted-foreground">
        This page does not exist or is no longer available in the store.
      </p>
      <Link href="/catalog" className={buttonVariants({ size: "lg", className: "mt-8" })}>
        Browse catalog
      </Link>
    </main>
  );
}
