import { api } from "../api/client";
import { stationToast } from "./station-toast";

export async function openInviteShare(accessToken: string): Promise<string | null> {
  try {
    const r = await api.createInviteLink(accessToken);
    return r.share_url || `${window.location.origin}${r.share_path}`;
  } catch (e) {
    const raw = e instanceof Error ? e.message : "Could not create invite link";
    let msg = raw;
    if (/inviter not eligible/i.test(raw)) {
      msg = "Finish username setup before sharing an invite link.";
    } else if (/inviter check failed/i.test(raw)) {
      msg = "Could not create your invite link. Try again in a moment.";
    }
    stationToast.error(msg);
    return null;
  }
}

export function notifyInviteReset() {
  stationToast.success("Invite link reset", {
    description: "Older links no longer work. Share the new one when you're ready.",
  });
}

export function notifyInviteReady() {
  stationToast.success("Invite link ready", {
    description: "Share it with someone you want on Parity.",
  });
}

export function notifyLinkCopied() {
  stationToast.success("Invite link copied");
}
