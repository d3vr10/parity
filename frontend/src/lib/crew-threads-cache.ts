import type { ChatThread } from "../api/client";

let cache: ChatThread[] | null = null;

export function getCachedCrewThreads(): ChatThread[] | null {
  return cache;
}

export function setCachedCrewThreads(threads: ChatThread[]): void {
  cache = threads;
}

export function clearCrewThreadsCache(): void {
  cache = null;
}