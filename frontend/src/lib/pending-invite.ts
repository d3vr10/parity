const KEY = "parity.pending_invite_token";

export function setPendingInviteToken(token: string) {
  sessionStorage.setItem(KEY, token);
}

export function peekPendingInviteToken(): string | null {
  return sessionStorage.getItem(KEY);
}

export function clearPendingInviteToken() {
  sessionStorage.removeItem(KEY);
}
