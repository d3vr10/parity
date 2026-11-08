import type * as React from "react";
import { Link } from "react-router-dom";
import { cn } from "../../lib/utils";

type ListRowProps = {
  title: React.ReactNode;
  subtitle?: React.ReactNode;
  leading?: React.ReactNode;
  meta?: React.ReactNode;
  trailing?: React.ReactNode;
  unread?: boolean;
  selected?: boolean;
  to?: string;
  onClick?: () => void;
  /** Fires after navigation intent (e.g. open thread on server). Use with `to`. */
  linkOnClick?: (e: React.MouseEvent<HTMLAnchorElement>) => void;
  /** `location.state` for client navigations (e.g. `partnerUserId`). */
  linkState?: unknown;
  onContextMenu?: React.MouseEventHandler;
  onPointerDown?: React.PointerEventHandler;
  onPointerUp?: React.PointerEventHandler;
  onPointerCancel?: React.PointerEventHandler;
  onPointerMove?: React.PointerEventHandler;
  className?: string;
};

export function ListRow({
  title,
  subtitle,
  leading,
  meta,
  trailing,
  unread,
  selected,
  to,
  onClick,
  linkOnClick,
  linkState,
  onContextMenu,
  onPointerDown,
  onPointerUp,
  onPointerCancel,
  onPointerMove,
  className,
}: ListRowProps) {
  const rowClass = cn(
    "group flex min-h-16 w-full items-center gap-3.5 rounded-panel px-3 py-2.5 text-left",
    (to || onClick) && "press focus-ring cursor-pointer hover:bg-muted/70",
    selected && "bg-them/10 shadow-none hover:bg-them/15",
    className,
  );

  const content = (
    <>
      {leading && <span className="shrink-0">{leading}</span>}
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="flex items-baseline justify-between gap-3">
          <span className={cn("truncate text-body text-foreground", unread ? "font-bold" : "font-normal")}>{title}</span>
          {meta && (
            <span className={cn("shrink-0 text-caption", unread ? "font-bold text-them-ink" : "text-muted-foreground")}>
              {meta}
            </span>
          )}
        </span>
        {(subtitle || unread) && (
          <span className="flex items-center justify-between gap-3">
            <span className={cn("truncate text-small", unread ? "text-foreground" : "text-muted-foreground")}>
              {subtitle}
            </span>
            {unread && (
              <span className="flex shrink-0 items-center">
                <span aria-hidden className="size-2.5 rounded-full bg-them" />
                <span className="sr-only">Unread</span>
              </span>
            )}
          </span>
        )}
      </span>
      {trailing && <span className="shrink-0 text-muted-foreground">{trailing}</span>}
    </>
  );

  if (to) {
    return (
      <Link
        to={to}
        state={linkState}
        className={rowClass}
        aria-current={selected ? "page" : undefined}
        onClick={linkOnClick}
        onContextMenu={onContextMenu}
        onPointerDown={onPointerDown}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerCancel}
        onPointerMove={onPointerMove}
      >
        {content}
      </Link>
    );
  }
  if (onClick) {
    return (
      <button
        type="button"
        onClick={onClick}
        className={rowClass}
        aria-current={selected ? "true" : undefined}
        aria-pressed={selected}
        onContextMenu={onContextMenu}
        onPointerDown={onPointerDown}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerCancel}
        onPointerMove={onPointerMove}
      >
        {content}
      </button>
    );
  }
  return <div className={rowClass}>{content}</div>;
}
