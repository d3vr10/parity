import { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { checkUsernameAvailability } from "../auth";
import { useAuth } from "../AuthContext";
import { peekPendingInviteToken } from "../lib/pending-invite";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";

export function InvitePage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const linkToken = peekPendingInviteToken() ?? (location.state as { inviteToken?: string } | null)?.inviteToken ?? "";
  const [inviteCode, setInviteCode] = useState("");
  const [username, setUsername] = useState("");
  const [usernameHint, setUsernameHint] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const usernameOk = useMemo(() => username.trim().length >= 3, [username]);
  const usingLink = linkToken.length > 0;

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

  useEffect(() => {
    if (auth.loading || !auth.accessToken) {
      return;
    }
    const pending = peekPendingInviteToken();
    if (pending) {
      navigate(`/i/${pending}`, { replace: true });
      return;
    }
    navigate("/queue", { replace: true });
  }, [auth.loading, auth.accessToken, navigate]);

  if (!auth.loading && auth.accessToken) {
    return null;
  }

  const run = async (fn: () => Promise<void>, to: "/onboarding" | "/i" | "/queue") => {
    setError(null);
    try {
      await fn();
      if (to === "/queue") {
        navigate("/queue", { replace: true });
        return;
      }
      navigate(to === "/i" ? `/i/${linkToken}` : "/onboarding", { replace: true });
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <Shell className="justify-center">
      <div className="flex flex-1 flex-col justify-center gap-8">
        <div className="space-y-2 text-center">
          <Wordmark />
          <p className="text-muted-foreground">
            {usingLink ? "Pick a username, then passkey." : "Invite code, username, then passkey."}
          </p>
        </div>
        {auth.identityUnavailable ? (
          <p className="text-center text-sm text-destructive">
            Identity API is not reachable. Start identity on port 8082, then reload.
          </p>
        ) : null}
        <div className="space-y-4">
          {!usingLink ? (
            <div className="space-y-2">
              <Label htmlFor="invite">Invite code</Label>
              <Input
                id="invite"
                value={inviteCode}
                onChange={(e) => setInviteCode(e.target.value)}
                autoComplete="off"
              />
            </div>
          ) : null}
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
            disabled={(!usingLink && !inviteCode.trim()) || !usernameOk || auth.loading}
            onClick={() =>
              run(
                () =>
                  usingLink
                    ? auth.registerWithLink(linkToken, username.trim())
                    : auth.register(inviteCode.trim(), username.trim()),
                usingLink ? "/i" : "/onboarding",
              )
            }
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
