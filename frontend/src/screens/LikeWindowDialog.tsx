import { useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "../components/ui/dialog";
import { Button } from "../components/ui/button";

function secondsLeft(endsAt: string): number {
  return Math.max(0, Math.ceil((new Date(endsAt).getTime() - Date.now()) / 1000));
}

function formatTimer(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export function LikeWindowDialog() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const callId = session.likeWindowCallId;
  const [endsAt, setEndsAt] = useState<string | null>(null);
  const [yourDecision, setYourDecision] = useState<"" | "like" | "pass">("");
  const [tick, setTick] = useState(0);
  const [hint, setHint] = useState<string | null>(null);
  const [partnerDecision, setPartnerDecision] = useState<"" | "like" | "pass">("");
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
        setPartnerDecision((s.partner_decision as "" | "like" | "pass") || "");
        if (s.state === "closed") {
          session.setLikeWindowCallId(null);
        }
      })
      .catch(() => session.setLikeWindowCallId(null));
  }, [auth.accessToken, callId, session]);

  useEffect(() => {
    if (!open || !auth.accessToken || !callId) {
      return;
    }
    const id = setInterval(() => {
      api.getCallState(auth.accessToken!, callId).then((s) => {
        setPartnerDecision((s.partner_decision as "" | "like" | "pass") || "");
        if (s.state === "closed" && !yourDecision) {
          session.setLikeWindowCallId(null);
        }
      });
    }, 2000);
    return () => clearInterval(id);
  }, [open, auth.accessToken, callId, session, yourDecision]);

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
    if (secondsLeft(endsAt) === 0) {
      session.setLikeWindowCallId(null);
    }
  }, [endsAt, tick, session]);

  const left = endsAt ? secondsLeft(endsAt) : 0;

  const decide = async (decision: "like" | "pass") => {
    if (!auth.accessToken || !callId) {
      return;
    }
    const resp = await api.submitDecision(auth.accessToken, callId, decision, `${decision}:${callId}`);
    if (decision === "like") {
      setYourDecision("like");
      if (resp.mutual_like) {
        setHint("It’s mutual — opening chat…");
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
      setHint("You’ll know if it’s mutual.");
      setTimeout(() => session.setLikeWindowCallId(null), 1200);
    } else {
      session.setLikeWindowCallId(null);
    }
  };

  return (
    <Dialog open={open} onOpenChange={() => {}}>
      <DialogContent
        onPointerDownOutside={(e) => e.preventDefault()}
        onEscapeKeyDown={(e) => e.preventDefault()}
      >
        <DialogHeader>
          <DialogTitle>Stay in touch?</DialogTitle>
          <DialogDescription>
            {endsAt ? `${formatTimer(left)} left` : "Decide before the window closes."}
            {partnerDecision === "like" ? " They liked you." : null}
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-3 pt-2">
          <Button
            className="w-full"
            disabled={yourDecision === "like"}
            onClick={() => decide("like")}
          >
            {yourDecision === "like" ? "Liked" : "Like"}
          </Button>
          <Button variant="link" className="w-full" onClick={() => decide("pass")}>
            Pass
          </Button>
          {hint ? <p className="text-center text-sm text-muted">{hint}</p> : null}
        </div>
      </DialogContent>
    </Dialog>
  );
}
