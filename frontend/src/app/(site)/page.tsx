import Link from "next/link";
import { ShoppingBagOpen } from "@phosphor-icons/react/dist/ssr";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

export default function Home() {
  return (
    <main className="relative mx-auto flex min-h-[calc(100vh-4.5rem)] w-full max-w-6xl flex-col justify-center px-6 py-16 sm:px-10">
      <FadeIn>
        <p className="mb-4 text-xs font-semibold uppercase tracking-[0.28em] text-muted-foreground">
          Phase 2 · Member auth
        </p>
        <h1 className="max-w-3xl font-[family-name:var(--font-display)] text-5xl font-extrabold leading-[0.95] tracking-tight text-foreground sm:text-7xl">
          SneakVault
        </h1>
        <p className="mt-5 max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
          Register or sign in to manage shipping addresses. Catalog and Midtrans checkout follow in
          later phases.
        </p>
      </FadeIn>

      <FadeIn delay={0.08} className="mt-10 flex flex-wrap items-center gap-3">
        <Link href="/register">
          <Button type="button" size="lg">
            <ShoppingBagOpen size={18} weight="bold" />
            Create account
          </Button>
        </Link>
        <Link href="/login">
          <Button type="button" variant="outline" size="lg">
            Sign in
          </Button>
        </Link>
        <Badge variant="secondary">JWT · addresses · Redis logout</Badge>
      </FadeIn>
    </main>
  );
}
