import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";

export function UsernameSetupPage() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const save = async () => {
    if (!auth.accessToken || username.trim().length < 3) {
      return;
    }
    setSaving(true);
    setError(null);
    try {
      await api.putSocialProfile(auth.accessToken, { username: username.trim() });
      await session.refreshProfile();
      navigate(session.needsProfile ? "/onboarding" : "/queue", { replace: true });
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Shell className="justify-center gap-8">
      <Wordmark />
      <div className="space-y-2">
        <h1 className="font-display text-xl font-semibold text-foreground">Choose a username</h1>
        <p className="text-sm text-muted-foreground">Lowercase letters, numbers, dots, and underscores only.</p>
      </div>
      <div className="space-y-2">
        <Label htmlFor="username">Username</Label>
        <Input id="username" value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="off" />
      </div>
      <Button className="w-full" disabled={saving || username.trim().length < 3} onClick={save}>
        Continue
      </Button>
      {error ? <p className="text-sm text-destructive">{error}</p> : null}
    </Shell>
  );
}
