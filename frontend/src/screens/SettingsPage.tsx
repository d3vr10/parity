import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api, type PreferencesCatalog, type PrivacySettings, type UserMatchPreferences, ApiError } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { PresetPicker } from "../components/preset-picker";
import { PartnerMark, SectionHeader } from "../components/parity";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Switch } from "../components/ui/switch";
import { loadDesignPreferences, saveDesignPreferences } from "../lib/design-preferences";
import { addPasskeyOnDevice, createDeviceLink } from "../auth";
import { ShareInvitePanel } from "../components/share-invite-panel";
import { notifyInviteReady, notifyInviteReset, openInviteShare } from "../lib/invite-share";
import type { Preset } from "../types/preset";
import { useTheme } from "../lib/theme";

export function SettingsPage() {
  const auth = useAuth();
  const session = useSession();
  const { theme, setTheme } = useTheme();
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
  const [telemetryEnabled, setTelemetryEnabled] = useState(true);
  const darkMode = theme === "dark";
  const [shareOpen, setShareOpen] = useState(false);
  const [shareUrl, setShareUrl] = useState("");
  const [prefCatalog, setPrefCatalog] = useState<PreferencesCatalog | null>(null);
  const [primaryIntent, setPrimaryIntent] = useState("");
  const [secondary1, setSecondary1] = useState("");
  const [secondary2, setSecondary2] = useState("");
  const [matchWith, setMatchWith] = useState("");
  const [gender, setGender] = useState("");
  const [topics, setTopics] = useState<string[]>([]);
  const [prefSaving, setPrefSaving] = useState(false);
  const [prefError, setPrefError] = useState<string | null>(null);
  const [privacy, setPrivacy] = useState<PrivacySettings | null>(null);
  const [avatarVersion, setAvatarVersion] = useState<number | undefined>();
  const [hasAvatar, setHasAvatar] = useState(false);
  const [avatarBusy, setAvatarBusy] = useState(false);
  const [avatarError, setAvatarError] = useState<string | null>(null);
  const [passkeyBusy, setPasskeyBusy] = useState(false);
  const [passkeyMessage, setPasskeyMessage] = useState<string | null>(null);
  const [linkCode, setLinkCode] = useState<string | null>(null);
  const [linkExpires, setLinkExpires] = useState<string | null>(null);
  const [linkBusy, setLinkBusy] = useState(false);
  const [hideContacts, setHideContacts] = useState<
    { partner_user_id: string; partner_label?: string; has_avatar?: boolean; avatar_version?: number }[]
  >([]);

  useEffect(() => {
    if (p) {
      setWant(p.want_preset);
      setOffer(p.offer_preset);
      setRelaxation(p.relaxation_enabled);
      setArea(p.coarse_area);
    }
  }, [p]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    void api
      .getPreferencesCatalog(auth.accessToken)
      .then((r) => setPrefCatalog(r.catalog))
      .catch(() => setPrefCatalog(null));
  }, [auth.accessToken]);

  useEffect(() => {
    const prefs = p?.preferences;
    if (!prefs) {
      return;
    }
    setPrimaryIntent(prefs.primary_intent ?? "");
    const sec = prefs.secondary_intents ?? [];
    setSecondary1(sec[0] ?? "");
    setSecondary2(sec[1] ?? "");
    setMatchWith(prefs.match_with ?? "");
    setGender(prefs.gender ?? "");
    setTopics(prefs.topics ?? []);
  }, [p?.preferences]);

  const syncPrefsFromServer = async () => {
    if (!auth.accessToken) {
      return;
    }
    try {
      const { preferences } = await api.getMePreferences(auth.accessToken);
      applyPrefsToForm(preferences);
    } catch {
      /* ignore */
    }
  };

  function applyPrefsToForm(prefs: UserMatchPreferences) {
    setPrimaryIntent(prefs.primary_intent ?? "");
    const sec = prefs.secondary_intents ?? [];
    setSecondary1(sec[0] ?? "");
    setSecondary2(sec[1] ?? "");
    setMatchWith(prefs.match_with ?? "");
    setGender(prefs.gender ?? "");
    setTopics(prefs.topics ?? []);
  }

  const toggleTopic = (id: string) => {
    setTopics((prev) => {
      if (prev.includes(id)) {
        return prev.filter((x) => x !== id);
      }
      if (prev.length >= 8) {
        return prev;
      }
      return [...prev, id];
    });
  };

  const saveMatchPreferences = async () => {
    if (!auth.accessToken || !prefCatalog) {
      return;
    }
    setPrefSaving(true);
    setPrefError(null);
    const secondaryRaw = [secondary1, secondary2].filter((x) => x && x !== primaryIntent);
    const secondary = [...new Set(secondaryRaw)];
    const body: Partial<UserMatchPreferences> = {
      catalog_version: prefCatalog.version,
      primary_intent: primaryIntent,
      secondary_intents: secondary,
      topics,
      match_with: matchWith,
      gender,
      needs_onboarding: false,
    };
    try {
      await api.updateMePreferences(auth.accessToken, body);
      await session.refreshProfile();
      await syncPrefsFromServer();
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        const data = e.body as { code?: string; message?: string } | undefined;
        setPrefError(data?.message ?? e.message);
      } else {
        setPrefError(e instanceof Error ? e.message : String(e));
      }
    } finally {
      setPrefSaving(false);
    }
  };

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    void api
      .getPrivacy(auth.accessToken)
      .then(setPrivacy)
      .catch(() => setPrivacy(null));
    void api
      .listContacts(auth.accessToken)
      .then((r) => setHideContacts(r.contacts ?? []))
      .catch(() => setHideContacts([]));
    if (p?.user_id) {
      void api.fetchAvatarBlob(auth.accessToken, p.user_id).then((blob) => {
        if (blob) {
          setHasAvatar(true);
        }
      });
    }
  }, [auth.accessToken, p?.user_id]);

  useEffect(() => {
    const prefs = loadDesignPreferences();
    setSoundEnabled(prefs.soundEnabled);
    setSoundVolume(prefs.soundVolume);
    setHapticsEnabled(prefs.hapticsEnabled);
    setTypingSoundEnabled(prefs.typingSoundEnabled);
    setShareTypingStatus(prefs.shareTypingStatus);
    setReducedMotion(prefs.reducedMotionOverride === true);
    setTelemetryEnabled(prefs.telemetryEnabled);
  }, []);

  const persistPrefs = (patch: Parameters<typeof saveDesignPreferences>[0]) => {
    saveDesignPreferences(patch);
  };

  const toggleDark = (on: boolean) => {
    setTheme(on ? "dark" : "light");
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
    <Shell className="gap-8">
      <div className="flex flex-col gap-8">
        <SectionHeader
          align="start"
          size="page"
          title="You"
          description="Queue presets, who you match with, and how the app feels."
        />

        <section className="flex flex-col gap-4">
          <SectionHeader
            align="start"
            size="section"
            title="Queue"
            description="Expression levels and area used when you join Meet."
          />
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

        {prefCatalog ? (
          <section className="flex flex-col gap-4 border-t border-border pt-8">
            <SectionHeader
              align="start"
              size="section"
              title="Match preferences"
              description="Who you can be paired with. Changing intent or who you match with is limited to once per day, and not while you are in the queue or on a call."
            />
            {prefError ? <p className="text-sm text-destructive">{prefError}</p> : null}
            <div className="space-y-2">
              <Label htmlFor="primary-intent">Primary intent</Label>
              <select
                id="primary-intent"
                className="flex h-10 w-full max-w-md rounded-md border border-input bg-background px-3 py-2 text-sm"
                value={primaryIntent}
                onChange={(e) => setPrimaryIntent(e.target.value)}
              >
                <option value="">Select…</option>
                {prefCatalog.intents.map((it) => (
                  <option key={it.id} value={it.id}>
                    {it.label}
                    {it.dating_type ? " (dating)" : ""}
                  </option>
                ))}
              </select>
            </div>
            <div className="grid max-w-md gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="sec1">Secondary intent (optional)</Label>
                <select
                  id="sec1"
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  value={secondary1}
                  onChange={(e) => setSecondary1(e.target.value)}
                >
                  <option value="">None</option>
                  {prefCatalog.intents
                    .filter((it) => it.id !== primaryIntent)
                    .map((it) => (
                      <option key={it.id} value={it.id}>
                        {it.label}
                      </option>
                    ))}
                </select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="sec2">Second secondary (optional)</Label>
                <select
                  id="sec2"
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  value={secondary2}
                  onChange={(e) => setSecondary2(e.target.value)}
                >
                  <option value="">None</option>
                  {prefCatalog.intents
                    .filter((it) => it.id !== primaryIntent && it.id !== secondary1)
                    .map((it) => (
                      <option key={it.id} value={it.id}>
                        {it.label}
                      </option>
                    ))}
                </select>
              </div>
            </div>
            <div className="grid max-w-md gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="match-with">Who to match with</Label>
                <select
                  id="match-with"
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  value={matchWith}
                  onChange={(e) => setMatchWith(e.target.value)}
                >
                  <option value="">Select…</option>
                  {prefCatalog.match_with.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="gender">Your gender</Label>
                <select
                  id="gender"
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  value={gender}
                  onChange={(e) => setGender(e.target.value)}
                >
                  <option value="">Select…</option>
                  {prefCatalog.genders.map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
            </div>
            <div className="space-y-2">
              <Label>Topics (up to 8)</Label>
              <div className="max-h-48 max-w-2xl space-y-3 overflow-y-auto rounded-md border border-border p-3 text-sm">
                {Object.entries(
                  prefCatalog.topics.reduce(
                    (acc, t) => {
                      const g = t.group_name || "other";
                      if (!acc[g]) acc[g] = [];
                      acc[g].push(t);
                      return acc;
                    },
                    {} as Record<string, PreferencesCatalog["topics"]>,
                  ),
                ).map(([group, list]) => (
                  <div key={group}>
                    <p className="mb-2 font-medium capitalize text-foreground">{group}</p>
                    <div className="flex flex-wrap gap-2">
                      {list.map((t) => (
                        <label
                          key={t.id}
                          className="flex cursor-pointer items-center gap-2 rounded border border-border bg-card px-2 py-1"
                        >
                          <input
                            type="checkbox"
                            checked={topics.includes(t.id)}
                            onChange={() => toggleTopic(t.id)}
                          />
                          {t.label}
                        </label>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
              <p className="text-xs text-muted-foreground">{topics.length} / 8 selected</p>
            </div>
            <Button onClick={() => void saveMatchPreferences()} disabled={prefSaving || !primaryIntent}>
              Save match preferences
            </Button>
          </section>
        ) : null}

        <section className="flex flex-col gap-4 border-t border-border pt-8">
          <SectionHeader
            align="start"
            size="section"
            title="Profile"
            description="How you appear to people you’ve matched with."
          />
          {p?.user_id ? (
            <div className="flex flex-wrap items-center gap-4">
              <PartnerMark
                id={p.user_id}
                name={p.username || p.display_name || "You"}
                hasAvatar={hasAvatar}
                avatarVersion={avatarVersion}
                size="lg"
              />
              <div className="flex flex-col gap-2">
                <input
                  id="avatar-file"
                  type="file"
                  accept="image/jpeg,image/png,image/webp,image/*"
                  className="hidden"
                  onChange={async (e) => {
                    const file = e.target.files?.[0];
                    e.target.value = "";
                    if (!file || !auth.accessToken) {
                      return;
                    }
                    setAvatarBusy(true);
                    setAvatarError(null);
                    try {
                      const { avatar_version } = await api.putAvatar(auth.accessToken, file);
                      setHasAvatar(true);
                      setAvatarVersion(avatar_version);
                    } catch (err) {
                      setAvatarError(err instanceof Error ? err.message : "Could not update photo");
                    } finally {
                      setAvatarBusy(false);
                    }
                  }}
                />
                <Button type="button" variant="outline" disabled={avatarBusy} asChild>
                  <label htmlFor="avatar-file">{hasAvatar ? "Change photo" : "Add photo"}</label>
                </Button>
                {hasAvatar ? (
                  <Button
                    type="button"
                    variant="ghost"
                    disabled={avatarBusy}
                    onClick={async () => {
                      if (!auth.accessToken) {
                        return;
                      }
                      setAvatarBusy(true);
                      setAvatarError(null);
                      try {
                        await api.deleteAvatar(auth.accessToken);
                        setHasAvatar(false);
                        setAvatarVersion(undefined);
                      } catch (err) {
                        setAvatarError(err instanceof Error ? err.message : "Could not remove photo");
                      } finally {
                        setAvatarBusy(false);
                      }
                    }}
                  >
                    Remove photo
                  </Button>
                ) : null}
                <p className="text-xs text-muted-foreground">JPEG stored at 256–512px. 3 changes per day, 10 per week. Removing does not count.</p>
                {avatarError ? <p className="text-xs text-destructive">{avatarError}</p> : null}
              </div>
            </div>
          ) : null}
          {privacy ? (
            <div className="flex flex-col gap-4">
              <div className="flex items-center justify-between gap-4">
                <div>
                  <p className="text-sm font-medium">Show profile photo</p>
                  <p className="text-xs text-muted-foreground">Contacts see your photo unless you hide it from them.</p>
                </div>
                <Switch
                  checked={privacy.show_avatar}
                  onCheckedChange={(v) => {
                    const next = { ...privacy, show_avatar: v };
                    setPrivacy(next);
                    if (auth.accessToken) {
                      void api.putPrivacy(auth.accessToken, { show_avatar: v, hides: next.hides });
                    }
                  }}
                />
              </div>
              <div className="flex items-center justify-between gap-4">
                <div>
                  <p className="text-sm font-medium">Last seen</p>
                  <p className="text-xs text-muted-foreground">Both of you must allow this, like WhatsApp.</p>
                </div>
                <Switch
                  checked={privacy.show_last_seen}
                  onCheckedChange={(v) => {
                    const next = { ...privacy, show_last_seen: v };
                    setPrivacy(next);
                    if (auth.accessToken) {
                      void api.putPrivacy(auth.accessToken, { show_last_seen: v, hides: next.hides });
                    }
                  }}
                />
              </div>
              <div className="flex items-center justify-between gap-4">
                <div>
                  <p className="text-sm font-medium">Online</p>
                  <p className="text-xs text-muted-foreground">Both of you must allow this.</p>
                </div>
                <Switch
                  checked={privacy.show_online}
                  onCheckedChange={(v) => {
                    const next = { ...privacy, show_online: v };
                    setPrivacy(next);
                    if (auth.accessToken) {
                      void api.putPrivacy(auth.accessToken, { show_online: v, hides: next.hides });
                    }
                  }}
                />
              </div>
              {hideContacts.length > 0 ? (
                <div className="space-y-2">
                  <p className="text-sm font-medium">Hide photo from</p>
                  <p className="text-xs text-muted-foreground">One-way. They can still show theirs to you.</p>
                  <ul className="flex flex-col gap-2">
                    {hideContacts.map((c) => {
                      const hide = (privacy.hides ?? []).find((h) => h.user_id === c.partner_user_id);
                      return (
                        <li key={c.partner_user_id} className="flex items-center justify-between gap-3">
                          <span className="truncate text-sm">{c.partner_label ?? "Someone"}</span>
                          <Switch
                            checked={Boolean(hide?.hide_avatar)}
                            onCheckedChange={(v) => {
                              const hides = (privacy.hides ?? []).filter((h) => h.user_id !== c.partner_user_id);
                              if (v || hide?.hide_last_seen || hide?.hide_online) {
                                hides.push({
                                  user_id: c.partner_user_id,
                                  hide_avatar: v,
                                  hide_last_seen: Boolean(hide?.hide_last_seen),
                                  hide_online: Boolean(hide?.hide_online),
                                });
                              }
                              const next = { ...privacy, hides };
                              setPrivacy(next);
                              if (auth.accessToken) {
                                void api.putPrivacy(auth.accessToken, next);
                              }
                            }}
                          />
                        </li>
                      );
                    })}
                  </ul>
                </div>
              ) : null}
            </div>
          ) : null}
          <div className="space-y-2">
            <Label htmlFor="display-name">Display name</Label>
            <Input
              id="display-name"
              defaultValue={p?.display_name?.trim() || p?.username || ""}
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
          <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap">
            <Button
              type="button"
              onClick={async () => {
                if (!auth.accessToken) {
                  return;
                }
                const url = await openInviteShare(auth.accessToken);
                if (!url) {
                  return;
                }
                setShareUrl(url);
                notifyInviteReady();
                setShareOpen(true);
              }}
            >
              Share invite link
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={async () => {
                if (!auth.accessToken) {
                  return;
                }
                const url = await openInviteShare(auth.accessToken);
                if (!url) {
                  return;
                }
                setShareUrl(url);
                notifyInviteReset();
                setShareOpen(true);
              }}
            >
              Reset invite link
            </Button>
          </div>
        </section>

        <section className="flex flex-col gap-4 border-t border-border pt-8">
          <SectionHeader
            align="start"
            size="section"
            title="Passkeys"
            description="Sign in on this device or link a new device without iCloud or Google passkey sync."
          />
          <div className="flex flex-col gap-3 rounded-lg border border-border p-4">
            <p className="text-sm font-medium">Link another device</p>
            <p className="text-xs text-muted-foreground">
              Generate a one-time code, then on the other device open{" "}
              <span className="font-mono text-foreground">{typeof window !== "undefined" ? `${window.location.origin}/link` : "/link"}</span>
              .
            </p>
            {linkCode ? (
              <div className="flex flex-col gap-1">
                <p className="font-mono text-2xl font-semibold tracking-widest">{linkCode}</p>
                {linkExpires ? (
                  <p className="text-xs text-muted-foreground">
                    Expires {new Date(linkExpires).toLocaleTimeString()} · single use
                  </p>
                ) : null}
              </div>
            ) : null}
            <Button
              type="button"
              variant="outline"
              disabled={linkBusy || !auth.accessToken}
              onClick={async () => {
                if (!auth.accessToken) {
                  return;
                }
                setLinkBusy(true);
                setPasskeyMessage(null);
                try {
                  const { code, expires_at } = await createDeviceLink(auth.accessToken);
                  setLinkCode(code);
                  setLinkExpires(expires_at);
                } catch (err) {
                  setPasskeyMessage(err instanceof Error ? err.message : "Could not create link code");
                } finally {
                  setLinkBusy(false);
                }
              }}
            >
              {linkBusy ? "Generating…" : linkCode ? "Generate new code" : "Generate link code"}
            </Button>
          </div>
          <div className="flex flex-col gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={passkeyBusy || !auth.accessToken}
              onClick={async () => {
                if (!auth.accessToken) {
                  return;
                }
                setPasskeyBusy(true);
                setPasskeyMessage(null);
                try {
                  await addPasskeyOnDevice(auth.accessToken);
                  setPasskeyMessage("Passkey added on this device.");
                } catch (err) {
                  setPasskeyMessage(err instanceof Error ? err.message : "Could not add passkey.");
                } finally {
                  setPasskeyBusy(false);
                }
              }}
            >
              {passkeyBusy ? "Waiting for device…" : "Add passkey on this device"}
            </Button>
            <p className="text-xs text-muted-foreground">
              Your existing passkeys keep working, including those synced from iCloud or Google Password Manager.
            </p>
            {passkeyMessage ? <p className="text-xs text-muted-foreground">{passkeyMessage}</p> : null}
          </div>
        </section>

        <section className="flex flex-col gap-4 border-t border-border pt-8">
          <SectionHeader
            align="start"
            size="section"
            title="Diagnostics"
            description="Anonymous connection metrics (jitter, loss, setup time). No names, IPs, or call IDs."
          />
          <div className="flex items-center justify-between gap-4">
            <div>
              <p className="text-sm font-medium">Call telemetry</p>
              <p className="text-xs text-muted-foreground">Off means nothing is exported from this browser.</p>
            </div>
            <Switch
              checked={telemetryEnabled}
              onCheckedChange={(v) => {
                setTelemetryEnabled(v);
                persistPrefs({ telemetryEnabled: v });
              }}
            />
          </div>
        </section>

        <section className="flex flex-col gap-4 border-t border-border pt-8">
          <SectionHeader
            align="start"
            size="section"
            title="Sound and motion"
            description="Local only — does not change what your match hears."
          />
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
              className="w-full accent-primary"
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
              <p className="text-xs text-muted-foreground">Same as the toggle in the app shell.</p>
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
      <ShareInvitePanel open={shareOpen} onOpenChange={setShareOpen} shareUrl={shareUrl} />
    </Shell>
  );
}
