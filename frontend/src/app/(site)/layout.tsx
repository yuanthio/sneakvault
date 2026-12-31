import type { ReactNode } from "react";
import { Suspense } from "react";

import { SiteFooter } from "@/features/auth/components/site-footer";
import { SiteHeader } from "@/features/auth";

// The footer reads live storefront categories and swallows fetch errors, which
// would otherwise let Next.js prerender it empty at build time.
export const dynamic = "force-dynamic";

// Loading boundaries live per route. One shared loading.tsx here would start
// streaming early and turn every notFound() below into HTTP 200.
export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col">
      <Suspense fallback={<div className="h-[6.5rem] border-b md:h-[3.8rem] border-border bg-white" />}>
        <SiteHeader />
      </Suspense>
      <div id="site-content" className="flex-1">
        {children}
      </div>
      <Suspense fallback={null}>
        <SiteFooter />
      </Suspense>
    </div>
  );
}
