import { useState } from "react";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { Button } from "./ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "./ui/dialog";

const REPORT_CATEGORIES = [
  { id: "harassment", label: "Harassment" },
  { id: "threats", label: "Threats" },
  { id: "spam", label: "Spam" },
  { id: "profile_photo", label: "Profile photo" },
  { id: "other", label: "Other" },
] as const;

export function SafetyMenu({
  partnerUserId,
  onDone,
}: {
  partnerUserId: string;
  onDone?: () => void;
}) {
  const auth = useAuth();
  const [open, setOpen] = useState(false);
  const [reportOpen, setReportOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<string | null>(null);

  const block = async () => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    try {
      await api.blockUser(auth.accessToken, partnerUserId);
      setMessage("Blocked. You won’t be matched or messaged.");
      setOpen(false);
      onDone?.();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Block failed");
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
      setMessage("Report submitted. Thank you.");
      setReportOpen(false);
      setOpen(false);
      onDone?.();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Report failed");
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Button variant="ghost" size="sm" className="text-muted-foreground" onClick={() => setOpen(true)}>
        Safety
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Safety</DialogTitle>
            <DialogDescription>Block or report this person. Blocks work both ways for matching and chat.</DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-2 pt-2">
            <Button variant="destructive" disabled={busy} onClick={block}>
              Block
            </Button>
            <Button variant="outline" disabled={busy} onClick={() => setReportOpen(true)}>
              Report
            </Button>
          </div>
        </DialogContent>
      </Dialog>
      <Dialog open={reportOpen} onOpenChange={setReportOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Report</DialogTitle>
            <DialogDescription>Pick the closest reason.</DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-2 pt-2">
            {REPORT_CATEGORIES.map((c) => (
              <Button key={c.id} variant="outline" disabled={busy} onClick={() => report(c.id)}>
                {c.label}
              </Button>
            ))}
          </div>
        </DialogContent>
      </Dialog>
      {message ? (
        <p className="text-center text-xs text-muted-foreground" role="status">
          {message}
        </p>
      ) : null}
    </>
  );
}
