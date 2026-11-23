import { useEffect, useMemo, useState } from "react";
import { Link, useLocation, useNavigate, useSearchParams } from "react-router-dom";
import { checkUsernameAvailability, googleAuthURL, startEmailSignIn } from "../auth";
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
  const [params] = useSearchParams();
  const linkToken = peekPendingInviteToken() ?? (location.state as { inviteToken?: string } | null)?.inviteToken ?? "";
  const [inviteCode, setInviteCode] = useState("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [emailSent, setEmailSent] = useState<string | null>(null);
  const [usernameHint, setUsernameHint] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(() => authErrorMessage(params.get("error")));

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
            {usingLink ? "Pick a username, then sign in." : "Invite to create an account. Sign in if you already have one."}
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
            variant="outline"
            className="w-full"
            disabled={auth.loading}
            onClick={() => {
              window.location.href = googleAuthURL({
                inviteCode: usingLink ? undefined : inviteCode.trim() || undefined,
                inviteToken: usingLink ? linkToken : undefined,
                username: username.trim() || undefined,
              });
            }}
          >
            Continue with Google
          </Button>
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              autoComplete="email"
            />
            <Button
              type="button"
              variant="outline"
              className="w-full"
              disabled={auth.loading || !email.trim()}
              onClick={async () => {
                setError(null);
                setEmailSent(null);
                try {
                  const res = await startEmailSignIn({
                    email: email.trim(),
                    invite_code: usingLink ? undefined : inviteCode.trim() || undefined,
                    invite_token: usingLink ? linkToken : undefined,
                    username: username.trim() || undefined,
                  });
                  setEmailSent(res.dev_link ?? "Check your email for a sign-in link.");
                } catch (e) {
                  setError(e instanceof Error ? e.message : String(e));
                }
              }}
            >
              Email me a sign-in link
            </Button>
            {emailSent ? (
              <p className="break-all text-xs text-muted-foreground">
                {emailSent.startsWith("http") ? (
                  <>
                    Dev link (SMTP off):{" "}
                    <a className="text-primary underline" href={emailSent}>
                      Open sign-in
                    </a>
                  </>
                ) : (
                  emailSent
                )}
              </p>
            ) : null}
          </div>
          <Button
            variant="ghost"
            className="w-full"
            disabled={auth.loading}
            onClick={() => run(() => auth.login(), "/queue")}
          >
            I already have a passkey
          </Button>
          <Link to="/link" className="press focus-ring text-center text-sm text-primary">
            Link this device with a code
          </Link>
          {error ? <p className="text-center text-sm text-destructive">{error}</p> : null}
        </div>
      </div>
    </Shell>
  );
}

function authErrorMessage(code: string | null): string | null {
  switch (code) {
    case "invite_required":
      return "New accounts need an invite. Enter your code, then try Google or email again.";
    case "google_unavailable":
      return "Google sign-in is not configured.";
    case "google_denied":
    case "google_state":
    case "google_exchange":
    case "google_userinfo":
      return "Google sign-in did not complete. Try again.";
    case "email_expired":
    case "email_token":
      return "That email link expired. Request a new one.";
    case "signup_failed":
      return "Could not create the account. Check the invite and username.";
    default:
      return code ? "Sign-in failed. Try again." : null;
  }
}
