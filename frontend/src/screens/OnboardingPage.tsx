import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { PresetPicker } from "../components/preset-picker";
import { SectionHeader } from "../components/parity";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Switch } from "../components/ui/switch";
import { getQueueSessionId } from "../lib/queue-session";
import type { Preset } from "../types/preset";

export function OnboardingPage() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const [want, setWant] = useState<Preset | "">("");
  const [offer, setOffer] = useState<Preset | "">("");
  const [area, setArea] = useState("");
  const [relaxation, setRelaxation] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const canSave = want && offer && area.trim().length > 0;

  const save = async () => {
    if (!auth.accessToken || !canSave) {
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const saved = await api.putProfile(auth.accessToken, {
        want_preset: want,
        offer_preset: offer,
        coarse_area: area.trim(),
        relaxation_enabled: relaxation,
      });
      await session.refreshProfile();
      await api.joinQueue(auth.accessToken, getQueueSessionId(saved.user_id));
      await session.refreshQueue();
      navigate("/queue", { replace: true });
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      if (/404 page not found|404 not found/i.test(msg)) {
        setError(
          "Gateway on :8081 is an old build or port is stuck. Run: make dev-backend-stop && make dev-backend, then check backend/scripts/dev-services.sh status (gateway should be running, not “port still in use”).",
        );
      } else {
        setError(msg);
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <Shell className="justify-between gap-8">
      <Wordmark />
      <SectionHeader
        align="start"
        size="page"
        title="Set up how you meet"
        description="Choose presets and area once — you can widen the match after 15 seconds in queue if you want."
      />
      <div className="flex flex-1 flex-col gap-8">
        <PresetPicker label="What you want" value={want} onChange={setWant} />
        <PresetPicker label="What you offer" value={offer} onChange={setOffer} />
        <div className="space-y-2">
          <Label htmlFor="area">Area</Label>
          <Input id="area" value={area} onChange={(e) => setArea(e.target.value)} placeholder="City or region" />
          <p className="text-xs text-muted-foreground">Never shown as a map. Two testers must use the same area string.</p>
        </div>
        <div className="flex items-center justify-between gap-4">
          <div className="space-y-1">
            <p className="text-sm font-medium">Widen the search if it takes a while</p>
            <p className="text-xs text-muted-foreground">Stays exact for the first 15 seconds.</p>
          </div>
          <Switch checked={relaxation} onCheckedChange={setRelaxation} />
        </div>
      </div>
      <Button className="w-full" disabled={!canSave || saving} onClick={save}>
        Find someone
      </Button>
      {error ? <p className="text-sm text-destructive">{error}</p> : null}
    </Shell>
  );
}
