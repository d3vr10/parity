import { useCallback, useEffect, useMemo, useState } from "react";
import { api, ApiError, type PreferencesCatalog, type UserMatchPreferences } from "../api/client";
import type { Preset } from "../types/preset";
import {
  INTENT_OPEN,
  callLevelFromProfile,
  defaultLanguages,
  loadPendingRows,
  parseInterests,
  savePendingRows,
  serializeInterests,
  type PendingMeetRow,
} from "../lib/meet-preferences";

export type MeetEditor = "level" | "intent" | "interests" | "languages" | "search" | null;

export function useMeetPreferences(
  accessToken: string | null,
  profile: {
    want_preset: Preset;
    offer_preset: Preset;
    coarse_area: string;
    relaxation_enabled: boolean;
    preferences?: UserMatchPreferences;
  } | null,
  scanning: boolean,
  onProfileRefresh: () => Promise<void>,
) {
  const [catalog, setCatalog] = useState<PreferencesCatalog | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [editor, setEditor] = useState<MeetEditor>(null);
  const [saving, setSaving] = useState(false);
  const [saveStatus, setSaveStatus] = useState<"idle" | "saved" | "error" | "offline">("idle");
  const [saveMessage, setSaveMessage] = useState<string | null>(null);
  const [pendingRows, setPendingRows] = useState<Set<PendingMeetRow>>(() => loadPendingRows());

  const [callLevel, setCallLevel] = useState<Preset>("voice");
  const [relaxation, setRelaxation] = useState(true);
  const [primaryIntent, setPrimaryIntent] = useState(INTENT_OPEN);
  const [secondaryIntents, setSecondaryIntents] = useState<string[]>([]);
  const [loveTopics, setLoveTopics] = useState<string[]>([]);
  const [intoTopics, setIntoTopics] = useState<string[]>([]);
  const [languages, setLanguages] = useState<string[]>(["en"]);

  const syncFromProfile = useCallback(() => {
    if (!profile) return;
    setCallLevel(callLevelFromProfile(profile.want_preset, profile.offer_preset));
    setRelaxation(profile.relaxation_enabled);
    const prefs = profile.preferences;
    if (prefs) {
      setPrimaryIntent(prefs.primary_intent || INTENT_OPEN);
      setSecondaryIntents(prefs.secondary_intents ?? []);
      const { love, into } = parseInterests(prefs);
      setLoveTopics(love);
      setIntoTopics(into);
      setLanguages(prefs.languages?.length ? prefs.languages : defaultLanguages());
    }
  }, [profile]);

  useEffect(() => {
    syncFromProfile();
  }, [syncFromProfile]);

  useEffect(() => {
    if (!accessToken) {
      setLoading(false);
      return;
    }
    let cancelled = false;
    (async () => {
      setLoading(true);
      setLoadError(null);
      try {
        const { catalog: cat } = await api.getPreferencesCatalog(accessToken);
        if (!cancelled) {
          setCatalog(cat);
        }
      } catch (e) {
        if (!cancelled) {
          setLoadError(e instanceof Error ? e.message : String(e));
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [accessToken]);

  const markPending = useCallback(
    (row: PendingMeetRow) => {
      if (!scanning) return;
      setPendingRows((prev) => {
        const next = new Set(prev);
        next.add(row);
        savePendingRows(next);
        return next;
      });
    },
    [scanning],
  );

  const clearPendingOnJoin = useCallback(() => {
    setPendingRows(new Set());
    savePendingRows(new Set());
  }, []);

  const saveCallLevelAndMode = useCallback(async () => {
    if (!accessToken || !profile) return;
    setSaving(true);
    setSaveStatus("idle");
    setSaveMessage(null);
    try {
      await api.putProfile(accessToken, {
        want_preset: callLevel,
        offer_preset: callLevel,
        coarse_area: profile.coarse_area,
        relaxation_enabled: relaxation,
      });
      markPending("level");
      markPending("search");
      await onProfileRefresh();
      setSaveStatus("saved");
    } catch (e) {
      if (e instanceof TypeError || (e instanceof ApiError && e.status >= 500)) {
        setSaveStatus("offline");
        setSaveMessage("Saved on this device. Will sync when you are back online.");
      } else {
        setSaveStatus("error");
        setSaveMessage(e instanceof Error ? e.message : String(e));
      }
    } finally {
      setSaving(false);
    }
  }, [accessToken, profile, callLevel, relaxation, markPending, onProfileRefresh]);

  const saveUserPreferences = useCallback(async () => {
    if (!accessToken || !catalog) return;
    setSaving(true);
    setSaveStatus("idle");
    setSaveMessage(null);
    const body = {
      catalog_version: catalog.version,
      primary_intent: primaryIntent,
      secondary_intents: primaryIntent === INTENT_OPEN ? [] : secondaryIntents.filter((x) => x && x !== primaryIntent),
      interests: serializeInterests(loveTopics, intoTopics),
      languages,
      match_with: profile?.preferences?.match_with ?? "match_anyone",
      gender: profile?.preferences?.gender ?? "gender_unspecified",
      needs_onboarding: false,
    };
    try {
      await api.updateMePreferences(accessToken, body);
      markPending("intent");
      markPending("interests");
      markPending("languages");
      await onProfileRefresh();
      setSaveStatus("saved");
    } catch (e) {
      if (e instanceof TypeError || (e instanceof ApiError && e.status >= 500)) {
        setSaveStatus("offline");
        setSaveMessage("Saved on this device. Will sync when you are back online.");
      } else {
        setSaveStatus("error");
        setSaveMessage(e instanceof Error ? e.message : String(e));
      }
    } finally {
      setSaving(false);
    }
  }, [
    accessToken,
    catalog,
    primaryIntent,
    secondaryIntents,
    loveTopics,
    intoTopics,
    languages,
    profile?.preferences,
    markPending,
    onProfileRefresh,
  ]);

  const intentLabel = useCallback(
    (id: string) => catalog?.intents.find((i) => i.id === id)?.label ?? (id === INTENT_OPEN ? "Open" : id),
    [catalog],
  );

  const topicLabel = useCallback(
    (id: string) => catalog?.topics.find((t) => t.id === id)?.label ?? id,
    [catalog],
  );

  const languageLabel = useCallback(
    (id: string) => catalog?.languages?.find((l) => l.id === id)?.label ?? id,
    [catalog],
  );

  const summary = useMemo(() => {
    const intentParts =
      primaryIntent === INTENT_OPEN
        ? ["Open"]
        : [primaryIntent, ...secondaryIntents].filter(Boolean).map((id) => intentLabel(id));
    const totalInterests = loveTopics.length + intoTopics.length;
    return {
      callLevel,
      intentParts,
      loveTopics,
      intoTopics,
      totalInterests,
      languages,
      relaxation,
    };
  }, [
    callLevel,
    primaryIntent,
    secondaryIntents,
    loveTopics,
    intoTopics,
    languages,
    relaxation,
    intentLabel,
  ]);

  return {
    catalog,
    loading,
    loadError,
    editor,
    setEditor,
    saving,
    saveStatus,
    saveMessage,
    pendingRows,
    clearPendingOnJoin,
    callLevel,
    setCallLevel,
    relaxation,
    setRelaxation,
    primaryIntent,
    setPrimaryIntent,
    secondaryIntents,
    setSecondaryIntents,
    loveTopics,
    setLoveTopics,
    intoTopics,
    setIntoTopics,
    languages,
    setLanguages,
    saveCallLevelAndMode,
    saveUserPreferences,
    intentLabel,
    topicLabel,
    languageLabel,
    summary,
  };
}