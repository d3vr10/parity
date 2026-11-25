import { FormEvent, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { completeDeviceLink } from "../auth";
import { useAuth } from "../AuthContext";
import { Button } from "../components/ui/button";
import { AuthStationLayout } from "../components/vesper/auth-layout";
import { KeyRound, Smartphone } from "lucide-react";

export function DeviceLinkPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const initialCode = useMemo(() => (params.get("code") ?? "").trim().toUpperCase(), [params]);
  const [code, setCode] = useState(initialCode);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (auth.loading || auth.accessToken) {
      navigate("/queue", { replace: true });
    }
  }, [auth.loading, auth.accessToken, navigate]);

  const submit = async (e?: FormEvent) => {
    e?.preventDefault();
    const trimmed = code.trim().toUpperCase();
    if (trimmed.length < 6) {
      setError("Enter the code from your other device.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const token = await completeDeviceLink(trimmed);
      auth.adoptSession(token);
      navigate("/queue", { replace: true });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  if (auth.loading || auth.accessToken) {
    return null;
  }

  return (
    <AuthStationLayout>
      <DeviceLinkForm
        code={code}
        setCode={setCode}
        error={error}
        busy={busy}
        onSubmit={submit}
      />
    </AuthStationLayout>
  );
}

function DeviceLinkForm({
  code,
  setCode,
  error,
  busy,
  onSubmit,
}: {
  code: string;
  setCode: (v: string) => void;
  error: string | null;
  busy: boolean;
  onSubmit: (e?: FormEvent) => void;
}) {
  return (
    <div className="panel">
      <form className="gate-body" onSubmit={(e) => void onSubmit(e)}>
        <div>
          <h2>Link this device</h2>
          <p className="sub-h">
            Enter the one-time code from Settings on a device where you are already signed in.
          </p>
        </div>
        <div className="field">
          <label htmlFor="link-code">One-time code</label>
          <div className="box">
            <Smartphone className="ico" strokeWidth={1.6} />
            <input
              id="link-code"
              className="code"
              value={code}
              onChange={(ev) => setCode(ev.target.value.toUpperCase())}
              placeholder="········"
              autoCapitalize="characters"
              autoComplete="off"
              spellCheck={false}
              maxLength={12}
            />
          </div>
          <div className="help">Settings → Link another device</div>
        </div>
        {error ? (
          <div className="notice err" role="alert">
            {error}
          </div>
        ) : null}
        <Button type="submit" size="block" disabled={busy}>
          <KeyRound className="ico" strokeWidth={1.6} />
          {busy ? "Waiting for passkey…" : "Continue with passkey"}
        </Button>
        <p className="fine">On a signed-in device, open Settings → Link another device.</p>
        <div className="gate-foot">
          <Link to="/" className="linkbtn">
            Back to sign in
          </Link>
        </div>
      </form>
    </div>
  );
}