import { FormEvent, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { completeDeviceLink } from "../auth";
import { useAuth } from "../AuthContext";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";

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
    <Shell className="justify-center">
      <div className="mx-auto flex w-full max-w-md flex-col gap-6">
        <div className="space-y-2 text-center">
          <Wordmark />
          <p className="text-muted-foreground">Link this device to your Parity account.</p>
        </div>
        <form className="flex flex-col gap-4" onSubmit={(e) => void submit(e)}>
          <div className="space-y-2">
            <Label htmlFor="link-code">One-time code</Label>
            <Input
              id="link-code"
              value={code}
              onChange={(ev) => setCode(ev.target.value.toUpperCase())}
              placeholder="8-character code"
              autoCapitalize="characters"
              autoComplete="off"
              spellCheck={false}
              maxLength={12}
            />
          </div>
          {error ? <p className="text-sm text-destructive">{error}</p> : null}
          <Button type="submit" disabled={busy}>
            {busy ? "Waiting for passkey…" : "Continue with passkey"}
          </Button>
        </form>
        <p className="text-center text-xs text-muted-foreground">
          On a device where you&apos;re already signed in, open Settings → Link another device.
        </p>
        <Link to="/" className="press focus-ring text-center text-sm text-primary">
          Back to sign in
        </Link>
      </div>
    </Shell>
  );
}