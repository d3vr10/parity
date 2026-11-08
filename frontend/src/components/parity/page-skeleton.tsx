import { Skeleton } from "../ui/skeleton";
import { cn } from "../../lib/utils";

export function SectionHeaderSkeleton({ className }: { className?: string }) {
  return (
    <div className={cn("flex flex-col gap-2.5", className)}>
      <Skeleton className="h-3 w-20 rounded-full" />
      <Skeleton className="h-9 w-56" />
      <Skeleton className="h-4 w-72 max-w-full" />
    </div>
  );
}

export function ListRowSkeleton() {
  return (
    <div className="flex min-h-16 items-center gap-3.5 px-3 py-2.5">
      <Skeleton className="size-10 shrink-0 rounded-full" />
      <div className="flex flex-1 flex-col gap-2">
        <div className="flex justify-between gap-4">
          <Skeleton className="h-4 w-28" />
          <Skeleton className="h-3 w-10" />
        </div>
        <Skeleton className="h-3.5 w-3/4" />
      </div>
    </div>
  );
}

export function CardSkeleton({ className }: { className?: string }) {
  return (
    <div className={cn("flex flex-col gap-4 rounded-panel border border-border/70 bg-card p-6", className)}>
      <Skeleton className="h-5 w-40" />
      <Skeleton className="h-4 w-full" />
      <Skeleton className="h-4 w-2/3" />
      <Skeleton className="mt-2 h-12 w-full" />
    </div>
  );
}

type PageSkeletonProps = {
  variant?: "list" | "detail" | "meet" | "profile" | "call";
  rows?: number;
  className?: string;
  label?: string;
  /** When the page already rendered its title, only pulse the body. */
  includeHeader?: boolean;
};

export function PageSkeleton({
  variant = "list",
  rows = 5,
  className,
  label = "Loading",
  includeHeader = true,
}: PageSkeletonProps) {
  return (
    <div role="status" aria-live="polite" className={cn("flex w-full flex-col gap-6", className)}>
      <span className="sr-only">{label}</span>
      {variant === "list" && (
        <>
          {includeHeader ? (
            <>
              <SectionHeaderSkeleton />
              <Skeleton className="h-12 w-full max-w-xs rounded-[14px]" />
            </>
          ) : null}
          <div className="flex flex-col">
            {Array.from({ length: rows }, (_, i) => (
              <ListRowSkeleton key={i} />
            ))}
          </div>
        </>
      )}
      {variant === "detail" && (
        <>
          <div className="flex items-center gap-3">
            <Skeleton className="size-14 rounded-full" />
            <div className="flex flex-col gap-2">
              <Skeleton className="h-5 w-32" />
              <Skeleton className="h-3.5 w-20" />
            </div>
          </div>
          <div className="flex flex-col gap-3">
            <Skeleton className="h-12 w-2/3 rounded-panel" />
            <Skeleton className="ml-auto h-12 w-1/2 rounded-panel" />
            <Skeleton className="h-16 w-3/4 rounded-panel" />
          </div>
          <Skeleton className="mt-auto h-12 w-full rounded-full" />
        </>
      )}
      {variant === "meet" && (
        <>
          <SectionHeaderSkeleton />
          <Skeleton className="aspect-[4/3] w-full rounded-stage" />
          <Skeleton className="h-12 w-full max-w-sm rounded-[14px]" />
          <Skeleton className="h-12 w-full max-w-sm" />
        </>
      )}
      {variant === "profile" && (
        <>
          <div className="flex flex-col items-center gap-3">
            <Skeleton className="size-20 rounded-full" />
            <Skeleton className="h-6 w-36" />
          </div>
          <CardSkeleton />
          <CardSkeleton />
        </>
      )}
      {variant === "call" && (
        <>
          <Skeleton className="min-h-[min(70dvh,32rem)] w-full flex-1 rounded-stage" />
          <div className="flex justify-around pt-2">
            <Skeleton className="size-11 rounded-full" />
            <Skeleton className="size-11 rounded-full" />
            <Skeleton className="size-11 rounded-full" />
          </div>
        </>
      )}
    </div>
  );
}
