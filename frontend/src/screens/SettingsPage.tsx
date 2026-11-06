import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { PresetPicker } from "../components/preset-picker";
import { AppNav, APP_SHELL_NAV_PADDING, AppPageHeader } from "../components/app-nav";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Switch } from "../components/ui/switch";
import { loadDesignPreferences, saveDesignPreferences } from "../lib/design-preferences";
import { cn } from "../lib/utils";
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
  const [soundEnabled, setSoundEnabled] = useState(true);
  const [soundVolume, setSoundVolume] = useState(0.65);
  const [hapticsEnabled, setHapticsEnabled] = useState(true);
  const [typingSoundEnabled, setTypingSoundEnabled] = useState(true);
  const [shareTypingStatus, setShareTypingStatus] = useState(true);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [darkMode, setDarkMode] = useState(false);

  useEffect(() => {
    if (p) {
      setWant(p.want_preset);
      setOffer(p.offer_preset);
      setRelaxation(p.relaxation_enabled);
      setArea(p.coarse_area);
    }
  }, [p]);

  useEffect(() => {
    const prefs = loadDesignPreferences();
    setSoundEnabled(prefs.soundEnabled);
    setSoundVolume(prefs.soundVolume);
    setHapticsEnabled(prefs.hapticsEnabled);
    setTypingSoundEnabled(prefs.typingSoundEnabled);
    setShareTypingStatus(prefs.shareTypingStatus);
    setReducedMotion(prefs.reducedMotionOverride === true);
    setDarkMode(document.documentElement.classList.contains("dark"));
  }, []);

  const persistPrefs = (patch: Parameters<typeof saveDesignPreferences>[0]) => {
    saveDesignPreferences(patch);
  };

  const toggleDark = (on: boolean) => {
    setDarkMode(on);
    document.documentElement.classList.toggle("dark", on);
    localStorage.setItem("parity.theme", on ? "dark" : "light");
  };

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
    <Shell className={cn("gap-8", APP_SHELL_NAV_PADDING)}>
      <AppPageHeader />
      <div className="flex flex-col gap-8">
        <section className="flex flex-col gap-4">
          <h2 className="font-display text-xl font-semibold text-ink">Queue</h2>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Widen the search if it takes a while</p>
              <p className="text-xs text-muted-foreground">Stays exact for the first 15 seconds.</p>
            </div>
            <Switch
              checked={relaxation}
              onCheckedChange={(v) => {
                setRelaxation(v);
              }}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="area">Area</Label>
            <Input id="area" value={area} onChange={(e) => setArea(e.target.value)} />
            <p className="text-xs text-muted-foreground">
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
        </section>

        <section className="flex flex-col gap-4 border-t border-line pt-8">
          <h2 className="font-display text-xl font-semibold text-ink">Profile</h2>
          <div className="space-y-2">
            <Label htmlFor="display-name">Display name</Label>
            <Input
              id="display-name"
              defaultValue={p?.display_name ?? ""}
              onBlur={(e) => {
                if (auth.accessToken) {
                  void api.putSocialProfile(auth.accessToken, { display_name: e.target.value });
                }
              }}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="bio">Bio</Label>
            <Input
              id="bio"
              defaultValue={p?.bio ?? ""}
              onBlur={(e) => {
                if (auth.accessToken) {
                  void api.putSocialProfile(auth.accessToken, { bio: e.target.value });
                }
              }}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="username-change">Username</Label>
            <Input id="username-change" defaultValue={p?.username ?? ""} disabled={!!p?.username_change_available_at} />
            {p?.username_change_available_at ? (
              <p className="text-xs text-muted-foreground">
                You can change your username after {new Date(p.username_change_available_at).toLocaleDateString()}.
              </p>
            ) : null}
          </div>
          <Link to="/contacts" className="text-sm text-primary">
            Contacts
          </Link>
        </section>

        <section className="flex flex-col gap-4 border-t border-line pt-8">
          <h2 className="font-display text-xl font-semibold text-ink">Sound and motion</h2>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Match sounds</p>
              <p className="text-xs text-muted-foreground">Proposal, accept, and mutual like cues.</p>
            </div>
            <Switch
              checked={soundEnabled}
              onCheckedChange={(v) => {
                setSoundEnabled(v);
                persistPrefs({ soundEnabled: v });
              }}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="volume">Volume</Label>
            <input
              id="volume"
              type="range"
              min={0}
              max={1}
              step={0.05}
              value={soundVolume}
              disabled={!soundEnabled}
              className="w-full accent-[var(--ink)]"
              onChange={(e) => {
                const v = Number(e.target.value);
                setSoundVolume(v);
                persistPrefs({ soundVolume: v });
              }}
            />
          </div>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Haptics</p>
              <p className="text-xs text-muted-foreground">Short vibration on accept and match.</p>
            </div>
            <Switch
              checked={hapticsEnabled}
              onCheckedChange={(v) => {
                setHapticsEnabled(v);
                persistPrefs({ hapticsEnabled: v });
              }}
            />
          </div>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Typing sounds</p>
              <p className="text-xs text-muted-foreground">Three quiet ticks when they start typing in chat.</p>
            </div>
            <Switch
              checked={typingSoundEnabled}
              disabled={!soundEnabled}
              onCheckedChange={(v) => {
                setTypingSoundEnabled(v);
                persistPrefs({ typingSoundEnabled: v });
              }}
            />
          </div>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Share when you are typing</p>
              <p className="text-xs text-muted-foreground">Lets your match see typing in chat.</p>
            </div>
            <Switch
              checked={shareTypingStatus}
              onCheckedChange={(v) => {
                setShareTypingStatus(v);
                persistPrefs({ shareTypingStatus: v });
              }}
            />
          </div>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Reduce motion</p>
              <p className="text-xs text-muted-foreground">Cross-fades instead of sliding halves.</p>
            </div>
            <Switch
              checked={reducedMotion}
              onCheckedChange={(v) => {
                setReducedMotion(v);
                persistPrefs({ reducedMotionOverride: v ? true : null });
              }}
            />
          </div>
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Dark theme</p>
              <p className="text-xs text-muted-foreground">Follows system unless you change it here.</p>
            </div>
            <Switch checked={darkMode} onCheckedChange={toggleDark} />
          </div>
        </section>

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
