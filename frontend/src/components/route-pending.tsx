import { AppNavSkeleton, PageSkeleton } from "./parity";

export function RoutePending({
  variant = "list",
  chrome = false,
}: {
  variant?: "list" | "detail" | "meet" | "profile" | "call";
  /** Include rail / mobile header / tab bar when AppShell is not mounted yet. */
  chrome?: boolean;
}) {
  const page = <PageSkeleton variant={variant} />;
  if (!chrome) {
    return page;
  }
  return <AppNavSkeleton>{page}</AppNavSkeleton>;
}
