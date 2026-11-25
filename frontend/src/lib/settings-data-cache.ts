import { api, type PreferencesCatalog, type PrivacySettings } from "../api/client";

export type HideContactRow = {
  partner_user_id: string;
  partner_label?: string;
  has_avatar?: boolean;
  avatar_version?: number;
};

export type SettingsBootstrap = {
  prefCatalog: PreferencesCatalog | null;
  privacy: PrivacySettings | null;
  hideContacts: HideContactRow[];
  crewKept: number | null;
  openThreads: number | null;
  hasAvatar: boolean;
  avatarVersion?: number;
};

let cache: SettingsBootstrap | null = null;
let inflight: Promise<SettingsBootstrap> | null = null;
let inflightKey: string | null = null;

export function getCachedSettingsBootstrap(): SettingsBootstrap | null {
  return cache;
}

export function clearSettingsDataCache(): void {
  cache = null;
  inflight = null;
  inflightKey = null;
}

export function setCachedSettingsBootstrap(next: SettingsBootstrap): void {
  cache = next;
}

export function patchCachedPrivacy(privacy: PrivacySettings): void {
  if (cache) {
    cache = { ...cache, privacy };
  } else {
    cache = {
      prefCatalog: null,
      privacy,
      hideContacts: [],
      crewKept: null,
      openThreads: null,
      hasAvatar: false,
    };
  }
}

export async function loadSettingsBootstrap(
  token: string,
  userId: string,
): Promise<SettingsBootstrap> {
  const key = `${token}:${userId}`;
  if (inflight && inflightKey === key) {
    return inflight;
  }
  inflightKey = key;
  inflight = (async () => {
    const [catalogRes, privacy, contactsRes, threadsRes, avatarBlob] = await Promise.all([
      api.getPreferencesCatalog(token).catch(() => ({ catalog: null as PreferencesCatalog | null })),
      api.getPrivacy(token).catch(() => null),
      api.listContacts(token).catch(() => ({ contacts: [] as HideContactRow[] })),
      api.listChatThreads(token).catch(() => ({ threads: [] })),
      api.fetchAvatarBlob(token, userId).catch(() => null),
    ]);
    const next: SettingsBootstrap = {
      prefCatalog: catalogRes.catalog ?? null,
      privacy,
      hideContacts: contactsRes.contacts ?? [],
      crewKept: contactsRes.contacts?.length ?? null,
      openThreads: threadsRes.threads
        ? threadsRes.threads.filter((t) => !t.archived).length
        : null,
      hasAvatar: Boolean(avatarBlob),
    };
    setCachedSettingsBootstrap(next);
    return next;
  })().finally(() => {
    inflight = null;
    inflightKey = null;
  });
  return inflight;
}