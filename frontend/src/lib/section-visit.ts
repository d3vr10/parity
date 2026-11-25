const STORAGE_KEY = "parity.sections.seen";

export type MainSection = "meet" | "crew" | "you";

function read(): Set<string> {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY);
    if (!raw) return new Set();
    return new Set(JSON.parse(raw) as string[]);
  } catch {
    return new Set();
  }
}

function write(seen: Set<string>) {
  try {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify([...seen]));
  } catch {
    /* ignore quota */
  }
}

export function hasVisitedSection(id: MainSection): boolean {
  return read().has(id);
}

export function markSectionVisited(id: MainSection): void {
  const seen = read();
  if (seen.has(id)) return;
  seen.add(id);
  write(seen);
}