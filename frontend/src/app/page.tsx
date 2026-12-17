import { ShoppingBagOpen } from "@phosphor-icons/react/dist/ssr";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { formatIDR } from "@/lib/format";

export default function Home() {
  return (
    <main className="relative mx-auto flex min-h-screen w-full max-w-6xl flex-col justify-center px-6 py-16 sm:px-10">
      <FadeIn>
        <p className="mb-4 text-xs font-semibold uppercase tracking-[0.28em] text-muted-foreground">
          Phase 1 foundation
        </p>
        <h1 className="max-w-3xl font-[family-name:var(--font-display)] text-5xl font-extrabold leading-[0.95] tracking-tight text-foreground sm:text-7xl">
          SneakVault
        </h1>
        <p className="mt-5 max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
          shadcn/ui primitives are installed (Origin UI–compatible foundation).
          Catalog, auth, and Midtrans checkout land in later phases.
        </p>
      </FadeIn>

      <FadeIn delay={0.08} className="mt-10 flex flex-wrap items-center gap-3">
        <Button type="button" size="lg">
          <ShoppingBagOpen size={18} weight="bold" />
          Browse soon
        </Button>
        <Button type="button" variant="outline" size="lg">
          API health
        </Button>
        <Badge variant="secondary">UI sample {formatIDR(1_299_000)}</Badge>
      </FadeIn>

      <FadeIn delay={0.14} className="mt-10 max-w-sm space-y-2">
        <Label htmlFor="kit-demo">shadcn input kit</Label>
        <Input id="kit-demo" placeholder="Search sneakers…" />
      </FadeIn>
    </main>
  );
}
