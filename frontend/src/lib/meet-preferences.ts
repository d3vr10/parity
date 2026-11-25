import type { Preset } from "../types/preset";
import type { UserInterest, UserMatchPreferences } from "../api/client";

export const INTENT_OPEN = "intent_open";

const PRESET_RANK: Record<Preset, number> = { text: 1, voice: 2, full: 3 };

export function negotiatedCallLevel(want: Preset, offer: Preset): Preset {
  return PRESET_RANK[want] <= PRESET_RANK[offer] ? want : offer;
}

export function callLevelFromProfile(want: Preset, offer: Preset): Preset {
  return negotiatedCallLevel(want, offer);
}

export function parseInterests(prefs?: UserMatchPreferences): { love: string[]; into: string[] } {
  if (!prefs) {
    return { love: [], into: [] };
  }
  if (prefs.interests?.length) {
    const love = prefs.interests.filter((i) => i.tier === "love").map((i) => i.topic_id);
    const into = prefs.interests.filter((i) => i.tier === "into").map((i) => i.topic_id);
    return { love, into };
  }
  return { love: [], into: prefs.topics ?? [] };
}

export function serializeInterests(love: string[], into: string[]): UserInterest[] {
  return [
    ...love.map((topic_id) => ({ topic_id, tier: "love" as const })),
    ...into.map((topic_id) => ({ topic_id, tier: "into" as const })),
  ];
}

export function defaultLanguages(navLang?: string): string[] {
  const code = (navLang ?? (typeof navigator !== "undefined" ? navigator.language : "en")).slice(0, 2).toLowerCase();
  const allowed = new Set(["en", "es", "fr", "de", "pt", "ja", "zh", "ko", "ar", "hi"]);
  return allowed.has(code) ? [code] : ["en"];
}

const PENDING_KEY = "parity.meet-prefs-pending";

export type PendingMeetRow = "level" | "intent" | "interests" | "languages" | "search";

export function loadPendingRows(): Set<PendingMeetRow> {
  try {
    const raw = localStorage.getItem(PENDING_KEY);
    if (!raw) return new Set();
    const arr = JSON.parse(raw) as PendingMeetRow[];
    return new Set(arr);
  } catch {
    return new Set();
  }
}

export function savePendingRows(rows: Set<PendingMeetRow>) {
  localStorage.setItem(PENDING_KEY, JSON.stringify([...rows]));
}

export function clearPendingRows() {
  localStorage.removeItem(PENDING_KEY);
}