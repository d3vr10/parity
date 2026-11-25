import { cn } from "../../lib/utils";

export function RefreshBar({ active, className }: { active?: boolean; className?: string }) {
  return (
    <div className={cn("refresh", active && "on", className)} aria-hidden>
      <i />
    </div>
  );
}