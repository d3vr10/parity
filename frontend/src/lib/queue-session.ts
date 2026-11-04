const KEY_PREFIX = "parity.queue_session_id.";

export function getQueueSessionId(userId: string): string {
  if (!userId) {
    return crypto.randomUUID();
  }
  const key = KEY_PREFIX + userId;
  let id = localStorage.getItem(key);
  if (!id) {
    id = crypto.randomUUID();
    localStorage.setItem(key, id);
  }
  return id;
}
