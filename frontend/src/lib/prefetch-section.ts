import type { NavDestination } from "../components/parity";
import { getCachedCrewThreads, setCachedCrewThreads } from "./crew-threads-cache";
import { loadSettingsBootstrap } from "./settings-data-cache";
import { api } from "../api/client";

const chunkStarted = new Set<NavDestination>();

export function prefetchSectionChunk(id: NavDestination): void {
  if (chunkStarted.has(id)) return;
  chunkStarted.add(id);
  switch (id) {
    case "meet":
      void import("../screens/QueuePage");
      break;
    case "chats":
      void import("../screens/CrewLayout");
      break;
    case "you":
      void import("../screens/SettingsPage");
      break;
    default:
      break;
  }
}

export function prefetchSectionData(
  id: NavDestination,
  token: string,
  userId: string,
): void {
  switch (id) {
    case "you":
      void loadSettingsBootstrap(token, userId);
      break;
    case "chats": {
      if (getCachedCrewThreads()) return;
      void api.listChatThreads(token).then((r) => setCachedCrewThreads(r.threads));
      break;
    }
    case "meet": {
      if (getCachedCrewThreads()) return;
      void api.listChatThreads(token).then((r) => setCachedCrewThreads(r.threads));
      break;
    }
    default:
      break;
  }
}

/** @deprecated use prefetchSectionChunk */
export function prefetchSection(id: NavDestination): void {
  prefetchSectionChunk(id);
}

export function prefetchCallScreen(): void {
  void import("../screens/CallPage");
}