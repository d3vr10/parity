import { useCallback, useEffect, useMemo, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";
import { ArchiveIcon, CheckIcon, EyeOffIcon, PinIcon, VolumeXIcon, XIcon } from "lucide-react";
import { stationToast } from "../lib/station-toast";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { ListRow, PartnerMark } from "./parity";
import { Button } from "./ui/button";
import { cn } from "../lib/utils";
import { formatShortTime } from "../lib/format-time";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "./ui/dialog";

const LONG_PRESS_MS = 480;

function sortInbox(threads: ChatThread[]): ChatThread[] {
  const pinned = threads.filter((t) => t.pinned);
  const rest = threads.filter((t) => !t.pinned);
  return [...pinned, ...rest];
}

function SelectionMark({ selected }: { selected: boolean }) {
  return (
    <span
      className={cn(
        "flex size-6 items-center justify-center rounded-full border",
        selected ? "border-them bg-them text-them-foreground" : "border-border bg-card",
      )}
      aria-hidden
    >
      {selected ? <CheckIcon className="size-3.5" /> : null}
    </span>
  );
}

export function ChatThreadList({
  threads,
  onThreadsChange,
  variant,
}: {
  threads: ChatThread[];
  onThreadsChange: (next: ChatThread[]) => void;
  variant: "inbox" | "archives";
}) {
  const auth = useAuth();
  const [selecting, setSelecting] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [confirmClear, setConfirmClear] = useState(false);
  const pressTimer = useRef<number | null>(null);
  const skipClick = useRef(false);
  const pressOrigin = useRef<{ x: number; y: number } | null>(null);

  const visible = useMemo(() => {
    const filtered =
      variant === "archives" ? threads.filter((t) => t.archived) : threads.filter((t) => !t.archived);
    return sortInbox(filtered);
  }, [threads, variant]);

  const selectedThreads = useMemo(
    () => selected.map((id) => visible.find((t) => t.thread_id === id)).filter(Boolean) as ChatThread[],
    [selected, visible],
  );

  const clearPress = () => {
    if (pressTimer.current != null) {
      window.clearTimeout(pressTimer.current);
      pressTimer.current = null;
    }
  };

  const enterSelect = useCallback((threadId: string) => {
    skipClick.current = true;
    setSelecting(true);
    setSelected((prev) => (prev.includes(threadId) ? prev : [...prev, threadId]));
  }, []);

  const exitSelect = () => {
    setSelecting(false);
    setSelected([]);
  };

  const toggle = (threadId: string) => {
    setSelected((prev) => (prev.includes(threadId) ? prev.filter((id) => id !== threadId) : [...prev, threadId]));
  };

  useEffect(() => {
    if (!selecting) {
      return;
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        exitSelect();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [selecting]);

  const applyPatches = async (
    ids: string[],
    body: Parameters<typeof api.patchChatState>[2],
    ok: string,
    mapLocal: (t: ChatThread) => ChatThread,
  ) => {
    if (!auth.accessToken || busy || ids.length === 0) {
      return;
    }
    setBusy(true);
    try {
      for (const id of ids) {
        await api.patchChatState(auth.accessToken, id, body);
      }
      onThreadsChange(threads.map((t) => (ids.includes(t.thread_id) ? mapLocal(t) : t)));
      stationToast.info(ok);
      exitSelect();
    } catch (e) {
      stationToast.error(e instanceof Error ? e.message : "Could not update chats");
    } finally {
      setBusy(false);
      setConfirmDelete(false);
      setConfirmClear(false);
    }
  };

  const pinSelected = async () => {
    const allPinned = selectedThreads.length > 0 && selectedThreads.every((t) => t.pinned);
    if (allPinned) {
      await applyPatches(selected, { pinned: false }, selected.length === 1 ? "Unpinned" : "Unpinned chats", (t) => ({
        ...t,
        pinned: false,
      }));
      return;
    }
    const toPin = selected.filter((id) => !visible.find((t) => t.thread_id === id)?.pinned);
    if (!auth.accessToken || busy || toPin.length === 0) {
      return;
    }
    setBusy(true);
    try {
      for (const id of toPin) {
        await api.patchChatState(auth.accessToken, id, { pinned: true });
      }
      const newly = new Set(toPin);
      const marked = threads.map((t) => (newly.has(t.thread_id) ? { ...t, pinned: true } : t));
      const prevPinned = marked.filter((t) => t.pinned && !newly.has(t.thread_id) && !t.archived);
      const added = toPin.map((id) => marked.find((t) => t.thread_id === id)).filter(Boolean) as ChatThread[];
      const rest = marked.filter((t) => !t.archived && !t.pinned);
      const archived = marked.filter((t) => t.archived);
      onThreadsChange([...prevPinned, ...added, ...rest, ...archived]);
      stationToast.info(toPin.length === 1 ? "Pinned" : "Pinned chats");
      exitSelect();
    } catch (e) {
      stationToast.error(e instanceof Error ? e.message : "Could not pin chats");
    } finally {
      setBusy(false);
    }
  };

  const archiveSelected = async () => {
    const archived = variant !== "archives";
    await applyPatches(
      selected,
      { archived, pinned: archived ? false : undefined },
      archived ? (selected.length === 1 ? "Archived" : "Archived chats") : "Moved to inbox",
      (t) => ({ ...t, archived, pinned: archived ? false : t.pinned }),
    );
  };

  const muteSelected = async () => {
    const allMuted = selectedThreads.length > 0 && selectedThreads.every((t) => t.muted);
    await applyPatches(
      selected,
      { muted: !allMuted },
      allMuted ? "Unmuted" : selected.length === 1 ? "Muted" : "Muted chats",
      (t) => ({ ...t, muted: !allMuted }),
    );
  };

  const clearSelected = async () => {
    await applyPatches(
      selected,
      { clear_history: true },
      selected.length === 1 ? "Chat cleared for you" : "Chats cleared for you",
      (t) => t,
    );
  };

  const deleteSelected = async () => {
    if (!auth.accessToken || busy || selected.length === 0) {
      return;
    }
    setBusy(true);
    try {
      for (const id of selected) {
        await api.patchChatState(auth.accessToken, id, { hidden: true });
      }
      onThreadsChange(threads.filter((t) => !selected.includes(t.thread_id)));
      stationToast.info(selected.length === 1 ? "Conversation hidden" : "Conversations hidden");
      exitSelect();
    } catch (e) {
      stationToast.error(e instanceof Error ? e.message : "Could not hide chats");
    } finally {
      setBusy(false);
      setConfirmDelete(false);
    }
  };

  if (visible.length === 0) {
    return null;
  }

  const allPinned = selectedThreads.length > 0 && selectedThreads.every((t) => t.pinned);
  const allMuted = selectedThreads.length > 0 && selectedThreads.every((t) => t.muted);

  return (
    <div className="flex flex-col gap-1">
      <div role={selecting ? "listbox" : "list"} aria-multiselectable={selecting || undefined} aria-label="Conversations">
        {visible.map((t) => {
          const label = t.partner_label ?? "Someone";
          const meta = formatShortTime(t.created_at);
          const isOn = selected.includes(t.thread_id);
          const startPress = (e: ReactPointerEvent) => {
            pressOrigin.current = { x: e.clientX, y: e.clientY };
            clearPress();
            pressTimer.current = window.setTimeout(() => enterSelect(t.thread_id), LONG_PRESS_MS);
          };
          const endPress = () => {
            pressOrigin.current = null;
            clearPress();
          };
          return (
            <ListRow
              key={t.thread_id}
              to={selecting ? undefined : `/chat/${t.thread_id}`}
              onClick={selecting ? () => toggle(t.thread_id) : undefined}
              linkOnClick={(e) => {
                if (skipClick.current) {
                  e.preventDefault();
                  skipClick.current = false;
                }
              }}
              linkState={{ partnerUserId: t.partner_user_id }}
              selected={selecting && isOn}
              title={label}
              subtitle={t.muted ? "Muted" : t.archived ? "Archived" : undefined}
              meta={meta || undefined}
              leading={
                selecting ? (
                  <SelectionMark selected={isOn} />
                ) : (
                  <PartnerMark
                    id={t.partner_user_id}
                    name={label}
                    hasAvatar={t.has_avatar}
                    avatarVersion={t.avatar_version}
                    size="md"
                  />
                )
              }
              trailing={
                t.pinned && !selecting ? (
                  <PinIcon className="size-4 text-you" aria-label="Pinned" />
                ) : undefined
              }
              onContextMenu={(e) => {
                e.preventDefault();
                enterSelect(t.thread_id);
              }}
              onPointerDown={startPress}
              onPointerUp={endPress}
              onPointerCancel={endPress}
              onPointerMove={(e) => {
                const o = pressOrigin.current;
                if (!o) {
                  return;
                }
                const dx = e.clientX - o.x;
                const dy = e.clientY - o.y;
                if (dx * dx + dy * dy > 100) {
                  endPress();
                }
              }}
            />
          );
        })}
      </div>

      {selecting ? (
        <div className="sticky bottom-[calc(4.75rem+env(safe-area-inset-bottom))] z-30 mt-4 md:bottom-4">
          <div className="rounded-[var(--radius-panel)] border border-border bg-card/95 p-3 shadow-lift backdrop-blur-md">
            <div className="mb-3 flex items-center justify-between gap-2">
              <p className="text-small font-medium">
                {selected.length === 0
                  ? "Select chats"
                  : `${selected.length} selected`}
              </p>
              <Button type="button" variant="ghost" size="sm" className="min-h-10 min-w-10" onClick={exitSelect}>
                <XIcon className="size-4" aria-hidden />
                <span className="sr-only">Cancel</span>
              </Button>
            </div>
            <div className={cn("grid gap-2", variant === "inbox" ? "grid-cols-5" : "grid-cols-4")}>
              {variant === "inbox" ? (
                <Button type="button" variant="outline" size="sm" disabled={busy || selected.length === 0} onClick={() => void pinSelected()}>
                  <PinIcon className="size-4" aria-hidden />
                  {allPinned ? "Unpin" : "Pin"}
                </Button>
              ) : null}
              <Button type="button" variant="outline" size="sm" disabled={busy || selected.length === 0} onClick={() => void archiveSelected()}>
                <ArchiveIcon className="size-4" aria-hidden />
                {variant === "archives" ? "Restore" : "Archive"}
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={busy || selected.length === 0}
                onClick={() => setConfirmClear(true)}
              >
                Clear
              </Button>
              <Button type="button" variant="outline" size="sm" disabled={busy || selected.length === 0} onClick={() => void muteSelected()}>
                <VolumeXIcon className="size-4" aria-hidden />
                {allMuted ? "Unmute" : "Mute"}
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="text-alert"
                disabled={busy || selected.length === 0}
                onClick={() => setConfirmDelete(true)}
              >
                <EyeOffIcon className="size-4" aria-hidden />
                Hide
              </Button>
            </div>
          </div>
        </div>
      ) : (
        <p className="pt-2 text-caption text-muted-foreground">Touch and hold a chat to select several.</p>
      )}

      <Dialog open={confirmClear} onOpenChange={setConfirmClear}>
        <DialogContent className="max-w-sm text-center shadow-lift">
          <DialogHeader className="text-center sm:text-center">
            <DialogTitle className="font-display text-display-md">
              {selected.length === 1 ? "Clear this chat?" : `Clear ${selected.length} chats?`}
            </DialogTitle>
            <DialogDescription>
              Messages disappear for you only. The conversation and contact stay. They keep their copy.
            </DialogDescription>
          </DialogHeader>
          <div className="mt-5 grid grid-cols-2 gap-3">
            <Button variant="outline" className="h-12" onClick={() => setConfirmClear(false)}>
              Keep
            </Button>
            <Button variant="outline" className="h-12 text-alert" disabled={busy} onClick={() => void clearSelected()}>
              Clear
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      <Dialog open={confirmDelete} onOpenChange={setConfirmDelete}>
        <DialogContent className="max-w-sm text-center shadow-lift">
          <DialogHeader className="text-center sm:text-center">
            <DialogTitle className="font-display text-display-md">
              {selected.length === 1 ? "Hide this conversation?" : `Hide ${selected.length} conversations?`}
            </DialogTitle>
            <DialogDescription>
              Messages are kept. You can reopen it from New chat or Contacts. The other person keeps their copy.
            </DialogDescription>
          </DialogHeader>
          <div className="mt-5 grid grid-cols-2 gap-3">
            <Button variant="outline" className="h-12" onClick={() => setConfirmDelete(false)}>
              Keep
            </Button>
            <Button variant="outline" className="h-12 text-alert" disabled={busy} onClick={() => void deleteSelected()}>
              Hide
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
