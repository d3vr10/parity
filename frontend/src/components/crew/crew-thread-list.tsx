import { useMemo, type RefObject } from "react";
import { Link, useLocation } from "react-router-dom";
import { PinIcon, SearchIcon, SquarePenIcon } from "lucide-react";
import type { ChatThread } from "../../api/client";
import { VesperFace } from "../vesper/vesper-face";
import { formatShortTime } from "../../lib/format-time";
import { cn } from "../../lib/utils";
import { Button } from "../ui/button";

export type CrewThreadFilter = "all" | "pinned" | "archived";

function sortInbox(threads: ChatThread[]): ChatThread[] {
  const pinned = threads.filter((t) => t.pinned);
  const rest = threads.filter((t) => !t.pinned);
  return [...pinned, ...rest];
}

export function CrewThreadList({
  threads,
  filter,
  query,
  activeThreadId,
  onFilterChange,
  onQueryChange,
  onNewChat,
  unreadByThread,
  searchRef,
}: {
  threads: ChatThread[];
  filter: CrewThreadFilter;
  query: string;
  activeThreadId?: string;
  onFilterChange: (f: CrewThreadFilter) => void;
  onQueryChange: (q: string) => void;
  onNewChat: () => void;
  unreadByThread?: Record<string, number>;
  searchRef?: RefObject<HTMLInputElement | null>;
}) {
  const location = useLocation();

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    let list = threads.filter((t) => {
      if (filter === "archived") {
        return t.archived;
      }
      if (t.archived) {
        return false;
      }
      if (filter === "pinned" && !t.pinned) {
        return false;
      }
      const label = (t.partner_label ?? "someone").toLowerCase();
      return !q || label.includes(q);
    });
    list = sortInbox(list);
    return list;
  }, [threads, filter, query]);

  const activeCount = threads.filter((t) => !t.archived).length;

  return (
    <section className="panel list-panel" aria-labelledby="l-t">
      <h2 className="ptitle" id="l-t">
        Crew <small id="l-n">{activeCount} channel{activeCount === 1 ? "" : "s"}</small>
      </h2>
      <div className="tools">
        <div className="field">
          <div className="box">
            <SearchIcon className="ico" aria-hidden />
            <input
              ref={searchRef}
              id="crew-search"
              value={query}
              onChange={(e) => onQueryChange(e.target.value)}
              placeholder="Search crew"
              aria-label="Search crew"
              autoComplete="off"
            />
          </div>
        </div>
        <div className="seg" role="tablist" aria-label="Filter">
          {(
            [
              ["all", "All"],
              ["pinned", "Pinned"],
              ["archived", "Archived"],
            ] as const
          ).map(([id, label]) => (
            <button
              key={id}
              type="button"
              role="tab"
              aria-selected={filter === id}
              onClick={() => onFilterChange(id)}
            >
              {label}
            </button>
          ))}
        </div>
        <Button type="button" variant="ghost" size="sm" className="w-full justify-center" onClick={onNewChat}>
          <SquarePenIcon className="ico" aria-hidden />
          New chat
        </Button>
      </div>
      <div className={cn("threads", visible.length === 0 && "is-empty")} id="threads">
        {visible.map((t) => {
          const label = t.partner_label ?? "Someone";
          const unread = unreadByThread?.[t.thread_id] ?? 0;
          const last = t.muted ? "Muted" : t.archived ? "Archived" : "Open channel";
          const current = activeThreadId === t.thread_id;
          return (
            <Link
              key={t.thread_id}
              to={`/chat/${t.thread_id}`}
              state={{ partnerUserId: t.partner_user_id, from: location.pathname }}
              className={cn("thread", unread > 0 && "unread")}
              aria-current={current ? "true" : undefined}
            >
              <VesperFace
                id={t.partner_user_id}
                name={label}
                hasAvatar={t.has_avatar}
                avatarVersion={t.avatar_version}
              />
              <span className="nm">
                {label}
                {t.pinned ? <PinIcon className="ico" aria-label="Pinned" /> : null}
              </span>
              <span className="tm">{formatShortTime(t.created_at)}</span>
              <span className="last">{last}</span>
              <span className="meta">
                {unread > 0 ? <span className="badge">{unread}</span> : null}
              </span>
            </Link>
          );
        })}
        <div className="empty" id="empty">
          <b style={{ display: "block", font: "600 20px var(--font-display)", color: "var(--text)" }}>Nothing here</b>
          Crew you keep after a channel show up here.
        </div>
      </div>
    </section>
  );
}