import { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate, useSearchParams } from "react-router-dom";
import { checkUsernameAvailability, completeDeviceLink, googleAuthURL, startEmailSignIn } from "../auth";
import { useAuth } from "../AuthContext";
import { peekPendingInviteToken } from "../lib/pending-invite";
import { Button } from "../components/ui/button";
import { AuthStationLayout } from "../components/vesper/auth-layout";
import { KeyRound, Link2, Mail, Smartphone, Ticket, UserRound } from "lucide-react";

type AccessTab = "up" | "in";

export function InvitePage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [params] = useSearchParams();
  const linkToken = peekPendingInviteToken() ?? (location.state as { inviteToken?: string } | null)?.inviteToken ?? "";
  const [tab, setTab] = useState<AccessTab>(() => (location.hash === "#in" ? "in" : "up"));
  const [inviteCode, setInviteCode] = useState("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [emailSent, setEmailSent] = useState<string | null>(null);
  const [usernameHint, setUsernameHint] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(() => authErrorMessage(params.get("error")));
  const [linkCode, setLinkCode] = useState("");
  const [linkBusy, setLinkBusy] = useState(false);

  const usernameOk = useMemo(() => username.trim().length >= 3, [username]);
  const usingLink = linkToken.length > 0;

  useEffect(() => {
    const onHash = () => setTab(location.hash === "#in" ? "in" : "up");
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, [location.hash]);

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

  const pickTab = (next: AccessTab) => {
    setTab(next);
    setError(null);
    navigate(
      { pathname: location.pathname, search: location.search, hash: next === "in" ? "in" : "" },
      { replace: true },
    );
  };

  const submitDeviceLink = async () => {
    const trimmed = linkCode.trim().toUpperCase();
    if (trimmed.length < 6) {
      setError("That code is invalid or expired. Ask for a new one.");
      return;
    }
    setLinkBusy(true);
    setError(null);
    try {
      const token = await completeDeviceLink(trimmed);
      auth.adoptSession(token);
      navigate("/queue", { replace: true });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLinkBusy(false);
    }
  };

  return (
    <AuthStationLayout>
      <div className="panel">
        <div className="gtabs" role="tablist" aria-label="Account">
          <button
            type="button"
            className="subtab"
            role="tab"
            id="t-up"
            aria-selected={tab === "up"}
            aria-controls="p-up"
            onClick={() => pickTab("up")}
          >
            Create account
          </button>
          <button
            type="button"
            className="subtab"
            role="tab"
            id="t-in"
            aria-selected={tab === "in"}
            aria-controls="p-in"
            onClick={() => pickTab("in")}
          >
            Sign in
          </button>
        </div>

        <div className="gate-body" id="p-up" role="tabpanel" aria-labelledby="t-up" hidden={tab !== "up"}>
          <div>
            <h2>{usingLink ? "Choose a handle" : "Join with an invite"}</h2>
            <p className="sub-h">
              {usingLink
                ? "You were invited by a link. Pick a handle, then continue."
                : "Use a code, or open the link a crew member sent you."}
            </p>
          </div>
          {auth.identityUnavailable ? (
            <div className="notice err" role="alert">
              Identity API is not reachable. Start identity on port 8082, then reload.
            </div>
          ) : null}
          {!usingLink ? (
            <div className="field">
              <label htmlFor="invite">Invite code</label>
              <div className="box">
                <Ticket className="ico" strokeWidth={1.6} />
                <input
                  id="invite"
                  value={inviteCode}
                  onChange={(e) => setInviteCode(e.target.value)}
                  autoComplete="off"
                  placeholder="From a crew member"
                />
              </div>
            </div>
          ) : null}
          <div className="field">
            <label htmlFor="username">Handle</label>
            <div className="box">
              <UserRound className="ico" strokeWidth={1.6} />
              <input
                id="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                autoComplete="off"
                placeholder="3 or more characters"
              />
            </div>
            <div className="help" id="handle-help" aria-live="polite">
              {usernameHint === "Available" ? <span className="ok">{usernameHint}</span> : usernameHint ? (
                <span className="bad">{usernameHint}</span>
              ) : (
                "Your public name. It is not a password."
              )}
            </div>
          </div>
          <Button
            size="block"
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
            <KeyRound className="ico" strokeWidth={1.6} />
            Continue with passkey
          </Button>

          <div className="or">or</div>

          <Button
            variant="ghost"
            size="block"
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
          <div className="field">
            <label htmlFor="email">Email</label>
            <div className="box">
              <Mail className="ico" strokeWidth={1.6} />
              <input
                id="email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                autoComplete="email"
                placeholder="you@example.com"
              />
            </div>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="block"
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
                setEmailSent(res.dev_link ?? "Check your inbox for a sign-in link.");
              } catch (e) {
                setError(e instanceof Error ? e.message : String(e));
              }
            }}
          >
            <Mail className="ico" strokeWidth={1.6} />
            Email me a sign-in link
          </Button>
          {emailSent ? (
            <div className="notice" role="status">
              <Mail className="ico" strokeWidth={1.6} />
              <div>
                Check your inbox for a sign-in link.{" "}
                {emailSent.startsWith("http") ? (
                  <span style={{ color: "var(--muted)" }}>
                    Dev link:{" "}
                    <a className="linkbtn" href={emailSent}>
                      Open sign-in
                    </a>
                  </span>
                ) : (
                  <span style={{ color: "var(--muted)" }}>{emailSent}</span>
                )}
              </div>
            </div>
          ) : null}
          <p className="fine">Google and email still need an invite for new accounts.</p>
          {error && tab === "up" ? (
            <div className="notice err" role="alert">
              {error}
            </div>
          ) : null}
        </div>

        <div className="gate-body" id="p-in" role="tabpanel" aria-labelledby="t-in" hidden={tab !== "in"}>
          <div>
            <h2>Welcome back</h2>
            <p className="sub-h">Use the passkey on this device, or link a new one with a code.</p>
          </div>
          <Button
            size="block"
            disabled={auth.loading}
            onClick={() => run(() => auth.login(), "/queue")}
          >
            <KeyRound className="ico" strokeWidth={1.6} />
            Sign in with passkey
          </Button>

          <div className="or">new device</div>

          <div className="field">
            <label htmlFor="link-code">One-time code</label>
            <div className="box">
              <Smartphone className="ico" strokeWidth={1.6} />
              <input
                id="link-code"
                className="code"
                value={linkCode}
                onChange={(e) => setLinkCode(e.target.value.toUpperCase())}
                maxLength={12}
                autoComplete="off"
                placeholder="K7QM4XD2"
              />
            </div>
            <div className="help">Settings, then Link another device, on a signed-in device.</div>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="block"
            disabled={linkBusy || auth.loading}
            onClick={() => void submitDeviceLink()}
          >
            <Link2 className="ico" strokeWidth={1.6} />
            {linkBusy ? "Waiting for passkey…" : "Link this device"}
          </Button>

          <div className="gate-foot">
            No account?{" "}
            <button type="button" className="linkbtn" onClick={() => pickTab("up")}>
              Create one
            </button>
          </div>
          {error && tab === "in" ? (
            <div className="notice err" role="alert">
              {error}
            </div>
          ) : null}
        </div>
      </div>
    </AuthStationLayout>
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
      return "Could not create the account. Check the invite and handle.";
    default:
      return code ? "Sign-in failed. Try again." : null;
  }
}