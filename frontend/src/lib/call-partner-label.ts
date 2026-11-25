const storageKey = (callId: string) => `parity:call-partner-label:${callId}`;

export function readCachedPartnerLabel(callId: string): string | null {
  try {
    return sessionStorage.getItem(storageKey(callId));
  } catch {
    return null;
  }
}

export function cachePartnerLabel(callId: string, label: string) {
  const trimmed = label.trim();
  if (!trimmed || trimmed === "Match" || trimmed === "Someone") {
    return;
  }
  try {
    sessionStorage.setItem(storageKey(callId), trimmed);
  } catch {
    /* ignore quota */
  }
}

export type MediaPermissionKind = "camera" | "microphone";

export function parseMediaPermissionDenied(message: string, sendLevel: "text" | "voice" | "full"): MediaPermissionKind | null {
  if (!/not allowed|permission denied|NotAllowedError|PermissionDeniedError|denied by/i.test(message)) {
    return null;
  }
  if (/video|camera/i.test(message)) {
    return "camera";
  }
  if (/audio|microphone|mic/i.test(message)) {
    return "microphone";
  }
  if (sendLevel === "full") {
    return "camera";
  }
  if (sendLevel === "voice") {
    return "microphone";
  }
  return "camera";
}