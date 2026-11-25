import { ArchiveIcon, BanIcon, PinIcon, Trash2Icon, VolumeXIcon } from "lucide-react";
import { Link } from "react-router-dom";
import type { ChatThread } from "../../api/client";
import { VesperFace } from "../vesper/vesper-face";
import { formatShortTime } from "../../lib/format-time";
import { SafetyMenu } from "../safety-menu";
import { useState } from "react";

export function CrewFilePanel({
  thread,
  onPin,
  onMute,
  onArchive,
  onRemoveContact,
  onBlock,
  busy,
}: {
  thread: ChatThread | null;
  onPin: () => void;
  onMute: () => void;
  onArchive: () => void;
  onRemoveContact?: (trigger: HTMLElement) => void;
  onBlock: () => void;
  busy?: boolean;
}) {
  const [safetyOpen, setSafetyOpen] = useState(false);

  if (!thread) {
    return (
      <aside className="panel file" aria-label="Crew file">
        <h2 className="ptitle">Crew file</h2>
        <div className="file-empty">Select a channel to see details and options.</div>
      </aside>
    );
  }

  const label = thread.partner_label ?? "Someone";
  const met = thread.created_at ? `Matched ${formatShortTime(thread.created_at)}` : "Crew contact";

  return (
    <aside className="panel file" aria-label="Crew file">
      <h2 className="ptitle">Crew file</h2>
      <div id="file-body">
        <div className="file-top">
          <VesperFace
            id={thread.partner_user_id}
            name={label}
            hasAvatar={thread.has_avatar}
            avatarVersion={thread.avatar_version}
          />
          <b>{label}</b>
          <span>{met}</span>
        </div>
        {thread.call_id ? (
          <>
            <h3>Channel</h3>
            <div className="px-[18px] pb-4 text-[15px] text-muted-foreground">
              From call{" "}
              <Link to={`/call/${thread.call_id}`} className="text-[var(--blue)] underline-offset-2 hover:underline">
                {thread.call_id.slice(0, 8)}
              </Link>
            </div>
          </>
        ) : null}
        <h3>Options</h3>
        <div className="acts">
          <button type="button" className="btn ghost sm" disabled={busy} onClick={onPin}>
            <PinIcon className="ico" aria-hidden />
            {thread.pinned ? "Unpin" : "Pin"}
          </button>
          <button type="button" className="btn ghost sm" disabled={busy} onClick={onMute}>
            <VolumeXIcon className="ico" aria-hidden />
            {thread.muted ? "Unmute" : "Mute"}
          </button>
          <button type="button" className="btn ghost sm" disabled={busy} onClick={onArchive}>
            <ArchiveIcon className="ico" aria-hidden />
            {thread.archived ? "Restore" : "Archive"}
          </button>
          <button
            type="button"
            className="btn ghost sm"
            disabled={busy || !onRemoveContact}
            style={{ color: "var(--alert)" }}
            onClick={(e) => onRemoveContact?.(e.currentTarget)}
          >
            <Trash2Icon className="ico" aria-hidden />
            Remove contact
          </button>
          <button
            type="button"
            className="btn danger sm"
            disabled={busy}
            onClick={() => setSafetyOpen(true)}
          >
            <BanIcon className="ico" aria-hidden />
            Block and report
          </button>
        </div>
      </div>
      <SafetyMenu
        partnerUserId={thread.partner_user_id}
        partnerName={label}
        showTrigger={false}
        open={safetyOpen}
        onOpenChange={setSafetyOpen}
        onDone={onBlock}
      />
    </aside>
  );
}