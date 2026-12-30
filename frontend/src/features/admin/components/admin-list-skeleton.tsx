import { Skeleton } from "@/components/ui/skeleton";

type AdminListSkeletonProps = {
  rows?: number;
  withPhoto?: boolean;
};

export function AdminListSkeleton({ rows = 4, withPhoto = false }: AdminListSkeletonProps) {
  return (
    <div className="space-y-3" aria-hidden="true">
      {Array.from({ length: rows }, (_, index) => (
        <div key={index} className="flex items-center gap-4 border border-border bg-white p-4">
          {withPhoto ? <Skeleton className="h-16 w-14 shrink-0" /> : null}
          <div className="flex-1 space-y-2">
            <Skeleton className="h-4 w-40" />
            <Skeleton className="h-3 w-64" />
          </div>
          <Skeleton className="h-8 w-20" />
        </div>
      ))}
    </div>
  );
}

export function AdminPageSkeleton() {
  return (
    <div className="space-y-6" aria-hidden="true">
      <Skeleton className="h-10 w-48" />
      <Skeleton className="h-32 w-full" />
      <AdminListSkeleton />
    </div>
  );
}

export function AdminDashboardSkeleton() {
  return (
    <div className="space-y-8" aria-busy="true" aria-live="polite">
      <p className="sr-only">Loading dashboard</p>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {Array.from({ length: 4 }, (_, index) => (
          <div key={index} className="border border-border bg-white p-6">
            <Skeleton className="h-3 w-24" />
            <Skeleton className="mt-3 h-8 w-20" />
          </div>
        ))}
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <Skeleton className="h-[280px] w-full" />
        <Skeleton className="h-[280px] w-full" />
      </div>
      <AdminListSkeleton rows={3} />
    </div>
  );
}
