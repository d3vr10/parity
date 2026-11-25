import { useEffect, useState } from "react";
import { api } from "../../api/client";
import { useAuth } from "../../AuthContext";
import { Button } from "../ui/button";
import { VesperVeil } from "./vesper-veil";

const REPORT_CATEGORIES = [
  { id: "harassment", label: "Harassment or abuse" },
  { id: "explicit", label: "Unwanted explicit content" },
  { id: "spam", label: "Spam or scam" },
  { id: "underage", label: "Seems underage" },
  { id: "other", label: "Something else" },
] as const;

export function SafetySheet({
  open,
  onOpenChange,
  partnerUserId,
  partnerName = "them",
  onDone,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  partnerUserId: string;
  partnerName?: string;
  onDone: () => void;
}) {
  const auth = useAuth();
  const [mode, setMode] = useState<"menu" | "report">("menu");
  const [selected, setSelected] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const titleId = "rp-t";
  const descId = "rp-d";

  useEffect(() => {
    if (!open) {
      setMode("menu");
      setSelected(null);
      setBusy(false);
    }
  }, [open]);

  const close = () => onOpenChange(false);

  const block = async () => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    try {
      await api.blockUser(auth.accessToken, partnerUserId);
      close();
      onDone();
    } finally {
      setBusy(false);
    }
  };

  const sendReport = async () => {
    if (!auth.accessToken || !selected) {
      return;
    }
    setBusy(true);
    try {
      await api.reportUser(auth.accessToken, partnerUserId, selected);
      close();
      onDone();
    } finally {
      setBusy(false);
    }
  };

  if (mode === "menu") {
    return (
      <VesperVeil open={open} onClose={close} labelledBy={titleId} describedBy={descId}>
        <div className="sheet">
          <h2 id={titleId}>Safety</h2>
          <p id={descId}>
            Block or report this person. Blocks work both ways for matching and chat.
          </p>
          <div className="acts" style={{ justifyContent: "stretch", flexDirection: "column", alignItems: "stretch" }}>
            <Button variant="destructive" size="block" disabled={busy} onClick={() => void block()}>
              Block
            </Button>
            <Button variant="ghost" size="block" disabled={busy} onClick={() => setMode("report")}>
              Report {partnerName}
            </Button>
            <Button variant="ghost" size="sm" disabled={busy} onClick={close}>
              Cancel
            </Button>
          </div>
        </div>
      </VesperVeil>
    );
  }

  return (
    <VesperVeil open={open} onClose={close} labelledBy={titleId} describedBy={descId}>
      <div className="sheet">
        <h2 id={titleId} style={{ color: "var(--alert)" }}>
          Report {partnerName}
        </h2>
        <p id={descId}>Pick what happened. The channel stays as it is until you choose to leave.</p>
        <div className="reasons" role="radiogroup" aria-label="Reason">
          {REPORT_CATEGORIES.map((c) => (
            <button
              key={c.id}
              type="button"
              className="opt"
              role="radio"
              aria-checked={selected === c.id}
              disabled={busy}
              onClick={() => setSelected(c.id)}
            >
              <span className="n">{c.label}</span>
            </button>
          ))}
        </div>
        <div className="acts">
          <Button variant="ghost" size="sm" disabled={busy} onClick={() => setMode("menu")}>
            Back
          </Button>
          <Button variant="destructive" size="sm" disabled={busy || !selected} onClick={() => void sendReport()}>
            Send report
          </Button>
        </div>
      </div>
    </VesperVeil>
  );
}