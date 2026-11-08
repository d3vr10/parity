import { useEffect, useState } from "react";
import { api } from "../../api/client";
import { useAuth } from "../../AuthContext";
import { Button } from "../ui/button";
import { ResponsiveSheet } from "./responsive-sheet";

const REPORT_CATEGORIES = [
  { id: "harassment", label: "Harassment" },
  { id: "threats", label: "Threats" },
  { id: "spam", label: "Spam" },
  { id: "other", label: "Other" },
] as const;

function SafetyActions({
  partnerUserId,
  onDone,
}: {
  partnerUserId: string;
  onDone?: () => void;
}) {
  const auth = useAuth();
  const [reportOpen, setReportOpen] = useState(false);
  const [busy, setBusy] = useState(false);

  const block = async () => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    try {
      await api.blockUser(auth.accessToken, partnerUserId);
      onDone?.();
    } finally {
      setBusy(false);
    }
  };

  const report = async (category: string) => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    try {
      await api.reportUser(auth.accessToken, partnerUserId, category);
      setReportOpen(false);
      onDone?.();
    } finally {
      setBusy(false);
    }
  };

  if (reportOpen) {
    return (
      <div className="flex flex-col gap-2">
        <p className="text-small text-muted-foreground">Pick the closest reason.</p>
        {REPORT_CATEGORIES.map((c) => (
          <Button key={c.id} variant="outline" className="min-h-11" disabled={busy} onClick={() => void report(c.id)}>
            {c.label}
          </Button>
        ))}
        <Button variant="ghost" disabled={busy} onClick={() => setReportOpen(false)}>
          Back
        </Button>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <p className="text-small text-muted-foreground">
        Block or report this person. Blocks work both ways for matching and chat.
      </p>
      <Button variant="destructive" className="min-h-11" disabled={busy} onClick={() => void block()}>
        Block
      </Button>
      <Button variant="outline" className="min-h-11" disabled={busy} onClick={() => setReportOpen(true)}>
        Report
      </Button>
    </div>
  );
}

export function SafetySheet({
  open,
  onOpenChange,
  partnerUserId,
  onDone,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  partnerUserId: string;
  onDone: () => void;
}) {
  const [reportReset, setReportReset] = useState(0);

  useEffect(() => {
    if (!open) {
      setReportReset((n) => n + 1);
    }
  }, [open]);

  const done = () => {
    onOpenChange(false);
    onDone();
  };

  return (
    <ResponsiveSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Safety"
      description="Keep your conversation comfortable."
      drawerClassName="rounded-t-sheet"
    >
      <div className="px-6 pb-[calc(env(safe-area-inset-bottom)+1rem)] md:px-0 md:pb-0" key={reportReset}>
        <SafetyActions partnerUserId={partnerUserId} onDone={done} />
      </div>
    </ResponsiveSheet>
  );
}
