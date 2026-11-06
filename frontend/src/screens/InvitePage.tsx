import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { checkUsernameAvailability } from "../auth";
import { useAuth } from "../AuthContext";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";

export function InvitePage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const [inviteCode, setInviteCode] = useState("");
  const [username, setUsername] = useState("");
  const [usernameHint, setUsernameHint] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const usernameOk = useMemo(() => username.trim().length >= 3, [username]);

  useEffect(() => {
    if (username.trim().length < 3) {
      setUsernameHint(null);
      return;
    }
    const t = window.setTimeout(() => {
      checkUsernameAvailability(username)
        .then((r) => {
          if (r.available) {
            setUsernameHint("Available");
          } else {
            setUsernameHint(r.reason === "taken" ? "Taken" : "Invalid or reserved");
          }
        })
        .catch(() => setUsernameHint(null));
    }, 400);
    return () => window.clearTimeout(t);
  }, [username]);

  if (!auth.loading && auth.accessToken) {
    navigate("/queue", { replace: true });
    return null;
  }

  const run = async (fn: () => Promise<void>, to: "/onboarding" | "/queue") => {
    setError(null);
    try {
      await fn();
      navigate(to, { replace: true });
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <Shell className="justify-center">
      <div className="flex flex-1 flex-col justify-center gap-8">
        <div className="space-y-2 text-center">
          <Wordmark />
          <p className="text-muted-foreground">Invite code, username, then passkey.</p>
        </div>
        {auth.identityUnavailable ? (
          <p className="text-center text-sm text-destructive">
            Identity API is not reachable. Start identity on port 8082, then reload.
          </p>
        ) : null}
        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="invite">Invite code</Label>
            <Input
              id="invite"
              value={inviteCode}
              onChange={(e) => setInviteCode(e.target.value)}
              autoComplete="off"
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="username">Username</Label>
            <Input
              id="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="off"
            />
            {usernameHint ? <p className="text-xs text-muted-foreground">{usernameHint}</p> : null}
          </div>
          <Button
            className="w-full"
            disabled={!inviteCode.trim() || !usernameOk || auth.loading}
            onClick={() => run(() => auth.register(inviteCode.trim(), username.trim()), "/onboarding")}
          >
            Continue with passkey
          </Button>
          <Button
            variant="ghost"
            className="w-full"
            disabled={auth.loading}
            onClick={() => run(() => auth.login(), "/queue")}
          >
            I already have a passkey
          </Button>
          {error ? <p className="text-center text-sm text-destructive">{error}</p> : null}
        </div>
      </div>
    </Shell>
  );
}
