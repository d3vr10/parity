let contactCount = 0;
const listeners = new Set<() => void>();

export function getCrewContactCount(): number {
  return contactCount;
}

export function setCrewContactCount(n: number): void {
  contactCount = n;
  listeners.forEach((cb) => cb());
}

export function subscribeCrewContactCount(cb: () => void): () => void {
  listeners.add(cb);
  return () => listeners.delete(cb);
}