import { useNavigate } from "react-router-dom";
import { useEffect, useRef, useState } from "react";
import { stationToast } from "../lib/station-toast";
import { api, type CallStateResponse } from "../api/client";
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

async function pollMutual(token: string, callId: string, maxTries = 30): Promise<CallStateResponse | null> {
  for (let i = 0; i < maxTries; i++) {
    const st = await api.getCallState(token, callId);
    if (st.resolution === "mutual" || st.resolution === "no_mutual" || st.state === "closed") {
      return st;
    }
    await new Promise((r) => setTimeout(r, 400));
  }
  return null;
}

export function LikeWindowDialog() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const mobile = useIsMobile();
  const callId = session.likeWindowCallId;
  const [endsAt, setEndsAt] = useState<string | null>(null);
  const [yourDecision, setYourDecision] = useState<"" | "like" | "pass">("");
  const [earlyLike, setEarlyLike] = useState(false);
  const [resolution, setResolution] = useState<CallStateResponse["resolution"]>("");
  const [tick, setTick] = useState(0);
  const mutualCelebrated = useRef(false);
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
        setEarlyLike(Boolean(s.early_like));
        setResolution(s.resolution ?? "");
        if (s.resolution === "mutual" && !mutualCelebrated.current) {
          mutualCelebrated.current = true;
          sfx.mutualLike();
          stationToast.success("You are now contacts.");
        }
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
    if (!auth.accessToken || !callId || !open) {
      return;
    }
    const id = setInterval(() => {
      api
        .getCallState(auth.accessToken!, callId)
        .then((s) => {
          setResolution(s.resolution ?? "");
          if (s.resolution === "mutual" && !mutualCelebrated.current) {
            mutualCelebrated.current = true;
            sfx.mutualLike();
            stationToast.success("You are now contacts.");
          }
          if (s.state === "closed") {
            session.setLikeWindowCallId(null);
          }
        })
        .catch(() => {});
    }, 2000);
    return () => clearInterval(id);
  }, [auth.accessToken, callId, open, session]);

  useEffect(() => {
    if (!endsAt) {
      return;
    }
    if (Math.ceil((new Date(endsAt).getTime() - Date.now()) / 1000) <= 0) {
      session.setLikeWindowCallId(null);
    }
  }, [endsAt, tick, session]);

  const goToMutualChat = async () => {
    if (!auth.accessToken || !callId) {
      return;
    }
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
  };

  const decide = async (decision: "like" | "pass") => {
    if (!auth.accessToken || !callId) {
      return;
    }
    const resp = await api.submitDecision(auth.accessToken, callId, decision, `${decision}:${callId}`);
    if (decision === "pass") {
      session.setLikeWindowCallId(null);
      return;
    }
    if (!resp.recorded) {
      setYourDecision("like");
      return;
    }
    setYourDecision("like");
    const resolved = await pollMutual(auth.accessToken, callId);
    if (!resolved) {
      return;
    }
    if (resolved.resolution === "no_mutual" || resolved.state === "closed") {
      session.setLikeWindowCallId(null);
      return;
    }
    if (resolved.resolution === "mutual") {
      void goToMutualChat();
    }
  };

  const drain = drainProgress(endsAt);
  const preLiked = yourDecision === "like" || earlyLike;
  const waiting = preLiked && resolution === "pending";

  const body = (
    <>
      <div className="relative h-1 w-full overflow-hidden rounded-full bg-muted">
        <div
          className="absolute inset-y-0 right-0 bg-primary transition-[width] duration-1000 linear"
          style={{ width: `${100 - drain}%` }}
        />
      </div>
      {waiting ? (
        <p className="pt-4 text-muted-foreground">Waiting to see if they want to stay in touch too.</p>
      ) : (
        <div className="grid grid-cols-2 gap-3 pt-4">
          <Button className="h-12" disabled={preLiked} onClick={() => decide("like")}>
            {preLiked ? "Liked" : "Like"}
          </Button>
          <Button variant="outline" className="h-12" onClick={() => decide("pass")}>
            Pass
          </Button>
        </div>
      )}
    </>
  );

  const title = waiting ? "Waiting for them" : "Want to stay in touch?";

  if (mobile) {
    return (
      <Drawer open={open} onOpenChange={() => {}}>
        <DrawerContent className="rounded-t-[var(--radius-sheet)] border border-border px-6 pb-8">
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