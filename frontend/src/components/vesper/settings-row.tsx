import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";
import { cn } from "../../lib/utils";

export function SettingsRow({
  icon: Icon,
  title,
  description,
  trailing,
  stack,
  children,
  className,
}: {
  icon?: LucideIcon;
  title: string;
  description?: string;
  trailing?: ReactNode;
  stack?: boolean;
  children?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("srow", stack && "stack", className)}>
      {stack ? (
        children
      ) : (
        <>
          {Icon ? <Icon className="ico" aria-hidden /> : null}
          <div className="t">
            <b>{title}</b>
            {description ? <span>{description}</span> : null}
          </div>
          {trailing}
        </>
      )}
    </div>
  );
}