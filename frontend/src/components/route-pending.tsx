import { AppNavSkeleton, PageSkeleton } from "./parity";
import { Shell } from "./shell";

export function RoutePending({
  variant = "list",
  chrome = false,
}: {
  variant?: "list" | "detail" | "meet" | "profile" | "call";
  /** Include rail / mobile header / tab bar when AppShell is not mounted yet. */
  chrome?: boolean;
}) {
  const page = (
    <Shell className="gap-6">
      <PageSkeleton variant={variant} />
    </Shell>
  );
  if (!chrome) {
    return page;
  }
  return <AppNavSkeleton>{page}</AppNavSkeleton>;
}
