import { Skeleton } from "@/components/ui/skeleton";

export default function CatalogLoading() {
  return (
    <div className="mx-auto w-full max-w-6xl space-y-8 px-6 py-12 sm:px-10" aria-busy="true" aria-label="Loading catalog">
      <Skeleton className="h-10 w-56" />
      <div className="grid gap-10 lg:grid-cols-[15rem_minmax(0,1fr)]">
        <Skeleton className="h-64 w-full" />
        <div className="grid gap-6 sm:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <div key={index} className="space-y-3">
              <Skeleton className="aspect-[4/5] w-full rounded-none" />
              <Skeleton className="h-4 w-24" />
              <Skeleton className="h-5 w-40" />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
