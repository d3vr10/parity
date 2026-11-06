import { useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { sfx } from "../lib/sound";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "../components/ui/dialog";
import { Drawer, DrawerContent, DrawerDescription, DrawerHeader, DrawerTitle } from "../components/ui/drawer";
import { Button } from "../components/ui/button";
import { useIsMobile } from "../lib/use-media";

function drainProgress(endsAt: string | null): number {
  if (!endsAt) {
    return 100;
  }
  const total = 120;
  const left = Math.max(0, Math.ceil((new Date(endsAt).getTime() - Date.now()) / 1000));
  return (left / total) * 100;
}

export function LikeWindowDialog() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const mobile = useIsMobile();
  const callId = session.likeWindowCallId;
  const [endsAt, setEndsAt] = useState<string | null>(null);
  const [yourDecision, setYourDecision] = useState<"" | "like" | "pass">("");
  const [tick, setTick] = useState(0);
  const open = Boolean(callId);

  useEffect(() => {
    if (!auth.accessToken || !callId) {
      return;
    }
    api
      .getCallState(auth.accessToken, callId)
      .then((s) => {
        setEndsAt(s.like_window_ends_at ?? null);
        setYourDecision((s.your_decision as "" | "like" | "pass") || "");
        if (s.state === "closed") {
          session.setLikeWindowCallId(null);
        }
      })
      .catch(() => session.setLikeWindowCallId(null));
  }, [auth.accessToken, callId, session]);

  useEffect(() => {
    if (!open) {
      return;
    }
    const id = setInterval(() => setTick((t) => t + 1), 1000);
    return () => clearInterval(id);
  }, [open]);

  useEffect(() => {
    if (!endsAt) {
      return;
    }
    if (Math.ceil((new Date(endsAt).getTime() - Date.now()) / 1000) <= 0) {
      session.setLikeWindowCallId(null);
    }
  }, [endsAt, tick, session]);

  const decide = async (decision: "like" | "pass") => {
    if (!auth.accessToken || !callId) {
      return;
    }
    const resp = await api.submitDecision(auth.accessToken, callId, decision, `${decision}:${callId}`);
    if (decision === "pass") {
      session.setLikeWindowCallId(null);
      return;
    }
    setYourDecision("like");
    if (resp.mutual_like) {
      sfx.mutualLike();
      toast("You both liked. Chat is open");
      for (let i = 0; i < 12; i++) {
        const { threads } = await api.listChatThreads(auth.accessToken);
        const t = threads.find((x) => x.call_id === callId);
        if (t) {
          session.setLikeWindowCallId(null);
          navigate(`/chat/${t.thread_id}`);
          return;
        }
        await new Promise((r) => setTimeout(r, 400));
      }
      session.setLikeWindowCallId(null);
      navigate("/chat");
      return;
    }
    setTimeout(() => session.setLikeWindowCallId(null), 800);
  };

  const drain = drainProgress(endsAt);
  const body = (
    <>
      <div className="relative h-1 w-full overflow-hidden rounded-full bg-muted">
        <div
          className="absolute inset-y-0 right-0 bg-ink transition-[width] duration-1000 linear"
          style={{ width: `${100 - drain}%` }}
        />
      </div>
      <div className="grid grid-cols-2 gap-3 pt-4">
        <Button className="h-12" disabled={yourDecision === "like"} onClick={() => decide("like")}>
          {yourDecision === "like" ? "Liked" : "Like"}
        </Button>
        <Button variant="outline" className="h-12" onClick={() => decide("pass")}>
          Pass
        </Button>
      </div>
    </>
  );

  const title = "Want to stay in touch?";

  if (mobile) {
    return (
      <Drawer open={open} onOpenChange={() => {}}>
        <DrawerContent className="rounded-t-[var(--radius-sheet)] border-[1.5px] border-line px-6 pb-8">
          <DrawerHeader className="text-left">
            <DrawerTitle className="font-display text-[23px]">{title}</DrawerTitle>
            <DrawerDescription className="sr-only">Two minute window to like or pass</DrawerDescription>
          </DrawerHeader>
          {body}
        </DrawerContent>
      </Drawer>
    );
  }

  return (
    <Dialog open={open} onOpenChange={() => {}}>
      <DialogContent
        className="shadow-lift"
        onPointerDownOutside={(e) => e.preventDefault()}
        onEscapeKeyDown={(e) => e.preventDefault()}
      >
        <DialogHeader>
          <DialogTitle className="font-display text-[23px]">{title}</DialogTitle>
          <DialogDescription className="sr-only">Two minute window to like or pass</DialogDescription>
        </DialogHeader>
        {body}
      </DialogContent>
    </Dialog>
  );
}
