import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api, type PreferencesCatalog, type PrivacySettings, type UserMatchPreferences, ApiError } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { loadDesignPreferences, saveDesignPreferences } from "../lib/design-preferences";
import { addPasskeyOnDevice, createDeviceLink } from "../auth";
import { ShareInvitePanel } from "../components/share-invite-panel";
import { notifyInviteReady, notifyLinkCopied, openInviteShare } from "../lib/invite-share";
import type { Preset } from "../types/preset";
import { useTheme } from "../lib/theme";
import { SettingsPageView } from "./settings-page-view";
import { useSettingsBootstrap } from "../hooks/use-settings-bootstrap";
import { useSectionSkeleton } from "../hooks/use-section-skeleton";
import { PageSkeleton } from "../components/parity";
import {
  getCachedSettingsBootstrap,
  patchCachedPrivacy,
  setCachedSettingsBootstrap,
  type HideContactRow,
} from "../lib/settings-data-cache";

function boot() {
  return getCachedSettingsBootstrap();
}

export function SettingsPage() {
  const auth = useAuth();
  const session = useSession();
  const { theme, setTheme } = useTheme();
  const navigate = useNavigate();
  const p = session.profile;
  const { data: bootstrap, ready } = useSettingsBootstrap(auth.accessToken, p?.user_id);
  const showSkeleton = useSectionSkeleton("you", !ready);

  const initialDesign = loadDesignPreferences();
  const [want, setWant] = useState<Preset | "">(() => p?.want_preset ?? "");
  const [offer, setOffer] = useState<Preset | "">(() => p?.offer_preset ?? "");
  const [relaxation, setRelaxation] = useState(() => p?.relaxation_enabled ?? true);
  const [area, setArea] = useState(() => p?.coarse_area ?? "");
  const [saving, setSaving] = useState(false);
  const [soundEnabled, setSoundEnabled] = useState(initialDesign.soundEnabled);
  const [soundVolume, setSoundVolume] = useState(initialDesign.soundVolume);
  const [hapticsEnabled, setHapticsEnabled] = useState(initialDesign.hapticsEnabled);
  const [typingSoundEnabled, setTypingSoundEnabled] = useState(initialDesign.typingSoundEnabled);
  const [shareTypingStatus, setShareTypingStatus] = useState(initialDesign.shareTypingStatus);
  const [reducedMotion, setReducedMotion] = useState(initialDesign.reducedMotionOverride === true);
  const [telemetryEnabled, setTelemetryEnabled] = useState(initialDesign.telemetryEnabled);
  const [shareOpen, setShareOpen] = useState(false);
  const [shareUrl, setShareUrl] = useState("");
  const [prefCatalog, setPrefCatalog] = useState<PreferencesCatalog | null>(() => boot()?.prefCatalog ?? null);
  const [primaryIntent, setPrimaryIntent] = useState(() => p?.preferences?.primary_intent ?? "");
  const [secondary1, setSecondary1] = useState(() => p?.preferences?.secondary_intents?.[0] ?? "");
  const [secondary2, setSecondary2] = useState(() => p?.preferences?.secondary_intents?.[1] ?? "");
  const [matchWith, setMatchWith] = useState(() => p?.preferences?.match_with ?? "");
  const [gender, setGender] = useState(() => p?.preferences?.gender ?? "");
  const [topics, setTopics] = useState<string[]>(() => p?.preferences?.topics ?? []);
  const [prefSaving, setPrefSaving] = useState(false);
  const [prefError, setPrefError] = useState<string | null>(null);
  const [privacy, setPrivacy] = useState<PrivacySettings | null>(() => boot()?.privacy ?? null);
  const [avatarVersion, setAvatarVersion] = useState<number | undefined>();
  const [hasAvatar, setHasAvatar] = useState(() => boot()?.hasAvatar ?? false);
  const [avatarBusy, setAvatarBusy] = useState(false);
  const [avatarError, setAvatarError] = useState<string | null>(null);
  const [passkeyBusy, setPasskeyBusy] = useState(false);
  const [passkeyMessage, setPasskeyMessage] = useState<string | null>(null);
  const [linkCode, setLinkCode] = useState<string | null>(null);
  const [linkExpires, setLinkExpires] = useState<string | null>(null);
  const [linkBusy, setLinkBusy] = useState(false);
  const [hideContacts, setHideContacts] = useState<HideContactRow[]>(() => boot()?.hideContacts ?? []);
  const [hiddenOpen, setHiddenOpen] = useState(false);
  const [crewKept, setCrewKept] = useState<number | null>(() => boot()?.crewKept ?? null);
  const [openThreads, setOpenThreads] = useState<number | null>(() => boot()?.openThreads ?? null);
  const [linkTtl, setLinkTtl] = useState("");

  useEffect(() => {
    if (p) {
      setWant(p.want_preset);
      setOffer(p.offer_preset);
      setRelaxation(p.relaxation_enabled);
      setArea(p.coarse_area);
    }
  }, [p]);

  useEffect(() => {
    if (!bootstrap) {
      return;
    }
    setPrefCatalog(bootstrap.prefCatalog);
    setPrivacy(bootstrap.privacy);
    setHideContacts(bootstrap.hideContacts);
    setCrewKept(bootstrap.crewKept);
    setOpenThreads(bootstrap.openThreads);
    setHasAvatar(bootstrap.hasAvatar);
    setAvatarVersion(bootstrap.avatarVersion);
  }, [bootstrap]);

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

  const persistPrefs = (patch: Parameters<typeof saveDesignPreferences>[0]) => {
    saveDesignPreferences(patch);
  };

  useEffect(() => {
    if (!linkExpires) {
      setLinkTtl("");
      return;
    }
    const tick = () => {
      const left = Math.max(0, Math.floor((new Date(linkExpires).getTime() - Date.now()) / 1000));
      const m = Math.floor(left / 60);
      const s = String(left % 60).padStart(2, "0");
      setLinkTtl(`${m}:${s}`);
      if (left <= 0) {
        setLinkCode(null);
        setLinkExpires(null);
      }
    };
    tick();
    const id = window.setInterval(tick, 1000);
    return () => window.clearInterval(id);
  }, [linkExpires]);

  const hiddenCount = useMemo(() => {
    if (!privacy?.hides) {
      return 0;
    }
    return privacy.hides.filter((h) => h.hide_avatar || h.hide_last_seen || h.hide_online).length;
  }, [privacy?.hides]);

  const addNextTopic = () => {
    if (!prefCatalog) {
      return;
    }
    const next = prefCatalog.topics.find((t) => !topics.includes(t.id));
    if (next) {
      toggleTopic(next.id);
    }
  };

  const copyInvite = async () => {
    if (!auth.accessToken) {
      return;
    }
    const url = await openInviteShare(auth.accessToken);
    if (!url) {
      return;
    }
    try {
      await navigator.clipboard.writeText(url);
      notifyLinkCopied();
    } catch {
      setShareUrl(url);
      setShareOpen(true);
    }
  };

  const handle = p?.username || p?.display_name || "You";
  const subline = p?.bio?.trim() || p?.coarse_area?.trim() || "Crew dossier";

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

  if (showSkeleton) {
    return <PageSkeleton variant="profile" label="Loading You" />;
  }

  return (
    <>
      <SettingsPageView
        profile={p}
        handle={handle}
        subline={subline}
        want={want}
        offer={offer}
        setWant={setWant}
        setOffer={setOffer}
        relaxation={relaxation}
        setRelaxation={setRelaxation}
        area={area}
        setArea={setArea}
        saving={saving}
        onSaveQueue={() => void save()}
        prefCatalog={prefCatalog}
        primaryIntent={primaryIntent}
        setPrimaryIntent={setPrimaryIntent}
        secondary1={secondary1}
        setSecondary1={setSecondary1}
        secondary2={secondary2}
        setSecondary2={setSecondary2}
        matchWith={matchWith}
        setMatchWith={setMatchWith}
        gender={gender}
        setGender={setGender}
        topics={topics}
        toggleTopic={toggleTopic}
        addNextTopic={addNextTopic}
        prefSaving={prefSaving}
        prefError={prefError}
        onSaveMatchPrefs={() => void saveMatchPreferences()}
        privacy={privacy}
        setPrivacy={setPrivacy}
        onPutPrivacy={(body) => {
          if (!auth.accessToken) {
            return;
          }
          void api.putPrivacy(auth.accessToken, body).then((next) => {
            setPrivacy(next);
            patchCachedPrivacy(next);
          });
        }}
        hideContacts={hideContacts}
        hiddenOpen={hiddenOpen}
        setHiddenOpen={setHiddenOpen}
        hiddenCount={hiddenCount}
        hasAvatar={hasAvatar}
        avatarVersion={avatarVersion}
        avatarBusy={avatarBusy}
        avatarError={avatarError}
        onAvatarFile={async (file) => {
          if (!auth.accessToken) return;
          setAvatarBusy(true);
          setAvatarError(null);
          try {
            const { avatar_version } = await api.putAvatar(auth.accessToken, file);
            setHasAvatar(true);
            setAvatarVersion(avatar_version);
            const cached = getCachedSettingsBootstrap();
            if (cached) {
              setCachedSettingsBootstrap({ ...cached, hasAvatar: true, avatarVersion: avatar_version });
            }
          } catch (err) {
            setAvatarError(err instanceof Error ? err.message : "Could not update photo");
          } finally {
            setAvatarBusy(false);
          }
        }}
        onRemoveAvatar={async () => {
          if (!auth.accessToken) return;
          setAvatarBusy(true);
          setAvatarError(null);
          try {
            await api.deleteAvatar(auth.accessToken);
            setHasAvatar(false);
            setAvatarVersion(undefined);
            const cached = getCachedSettingsBootstrap();
            if (cached) {
              setCachedSettingsBootstrap({ ...cached, hasAvatar: false, avatarVersion: undefined });
            }
          } catch (err) {
            setAvatarError(err instanceof Error ? err.message : "Could not remove photo");
          } finally {
            setAvatarBusy(false);
          }
        }}
        crewKept={crewKept}
        openThreads={openThreads}
        passkeyBusy={passkeyBusy}
        passkeyMessage={passkeyMessage}
        onAddPasskey={async () => {
          if (!auth.accessToken) return;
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
        linkCode={linkCode}
        linkTtl={linkTtl}
        linkBusy={linkBusy}
        onGenerateLink={async () => {
          if (!auth.accessToken) return;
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
        theme={theme}
        setTheme={setTheme}
        soundEnabled={soundEnabled}
        setSoundEnabled={(v) => {
          setSoundEnabled(v);
          persistPrefs({ soundEnabled: v });
        }}
        soundVolume={soundVolume}
        setSoundVolume={(v) => {
          setSoundVolume(v);
          persistPrefs({ soundVolume: v });
        }}
        hapticsEnabled={hapticsEnabled}
        setHapticsEnabled={(v) => {
          setHapticsEnabled(v);
          persistPrefs({ hapticsEnabled: v });
        }}
        typingSoundEnabled={typingSoundEnabled}
        setTypingSoundEnabled={(v) => {
          setTypingSoundEnabled(v);
          persistPrefs({ typingSoundEnabled: v });
        }}
        shareTypingStatus={shareTypingStatus}
        setShareTypingStatus={(v) => {
          setShareTypingStatus(v);
          persistPrefs({ shareTypingStatus: v });
        }}
        reducedMotion={reducedMotion}
        setReducedMotion={(v) => {
          setReducedMotion(v);
          persistPrefs({ reducedMotionOverride: v ? true : null });
        }}
        telemetryEnabled={telemetryEnabled}
        setTelemetryEnabled={(v) => {
          setTelemetryEnabled(v);
          persistPrefs({ telemetryEnabled: v });
        }}
        onCopyInvite={() => void copyInvite()}
        onOpenShareInvite={async () => {
          if (!auth.accessToken) return;
          const url = await openInviteShare(auth.accessToken);
          if (!url) return;
          setShareUrl(url);
          notifyInviteReady();
          setShareOpen(true);
        }}
        onSignOut={async () => {
          await auth.logout();
          navigate("/", { replace: true });
        }}
        authAccessToken={auth.accessToken}
        onSocialBlur={(patch) => {
          if (auth.accessToken) {
            void api.putSocialProfile(auth.accessToken, patch);
          }
        }}
      />
      <ShareInvitePanel open={shareOpen} onOpenChange={setShareOpen} shareUrl={shareUrl} />
    </>
  );
}