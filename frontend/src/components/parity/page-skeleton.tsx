import { cn } from "../../lib/utils";
import {
  CallLoadingSkeleton,
  CrewLoadingSkeleton,
  ListLoadingSkeleton,
  MeetLoadingSkeleton,
  YouLoadingSkeleton,
} from "../vesper/loading-skeletons";

type PageSkeletonProps = {
  variant?: "list" | "detail" | "meet" | "profile" | "call";
  className?: string;
  label?: string;
  /** @deprecated Vesper layouts ignore this; kept for call sites. */
  rows?: number;
  includeHeader?: boolean;
};

export function PageSkeleton({
  variant = "list",
  className,
  label = "Loading",
}: PageSkeletonProps) {
  return (
    <div className={cn("w-full", className)} role="status" aria-live="polite" aria-label={label}>
      <span className="sr-only">{label}</span>
      {variant === "meet" ? <MeetLoadingSkeleton /> : null}
      {variant === "list" ? <ListLoadingSkeleton /> : null}
      {variant === "detail" ? <CrewLoadingSkeleton /> : null}
      {variant === "profile" ? <YouLoadingSkeleton /> : null}
      {variant === "call" ? <CallLoadingSkeleton /> : null}
    </div>
  );
}

/** Legacy exports for older call sites. */
export function SectionHeaderSkeleton() {
  return null;
}
export function ListRowSkeleton() {
  return null;
}
export function CardSkeleton() {
  return null;
}