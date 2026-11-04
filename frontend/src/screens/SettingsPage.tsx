import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { PresetPicker } from "../components/preset-picker";
import { AppNav } from "../components/app-nav";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Switch } from "../components/ui/switch";
import type { Preset } from "../types/preset";

export function SettingsPage() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const p = session.profile;
  const [want, setWant] = useState<Preset | "">("");
  const [offer, setOffer] = useState<Preset | "">("");
  const [relaxation, setRelaxation] = useState(true);
  const [area, setArea] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (p) {
      setWant(p.want_preset);
      setOffer(p.offer_preset);
      setRelaxation(p.relaxation_enabled);
      setArea(p.coarse_area);
    }
  }, [p]);

  const save = async () => {
    if (!auth.accessToken || !p || !want || !offer || !area.trim()) {
      return;
    }
    setSaving(true);
    await api.putProfile(auth.accessToken, {
      want_preset: want,
      offer_preset: offer,
      coarse_area: area.trim(),
      relaxation_enabled: relaxation,
    });
    await session.refreshProfile();
    setSaving(false);
  };

  return (
    <Shell className="gap-8 pb-24">
      <Wordmark />
      <div className="flex flex-col gap-6">
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm font-medium">Widen the search if it takes a while</p>
            <p className="text-xs text-muted">Stays exact for the first 15 seconds.</p>
          </div>
          <Switch checked={relaxation} onCheckedChange={setRelaxation} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="area">Area</Label>
          <Input id="area" value={area} onChange={(e) => setArea(e.target.value)} />
          <p className="text-xs text-muted">
            Must match your partner&apos;s area exactly. Leave queue and rejoin after changing.
          </p>
        </div>
        {want && offer ? (
          <>
            <PresetPicker label="What you want" value={want} onChange={setWant} />
            <PresetPicker label="What you offer" value={offer} onChange={setOffer} />
            <Button onClick={save} disabled={saving}>
              Save presets
            </Button>
          </>
        ) : null}
        <Button
          variant="link"
          onClick={async () => {
            await auth.logout();
            navigate("/", { replace: true });
          }}
        >
          Sign out
        </Button>
        <Button variant="ghost" onClick={() => navigate("/queue")}>
          Back to queue
        </Button>
      </div>
      <AppNav />
    </Shell>
  );
}
