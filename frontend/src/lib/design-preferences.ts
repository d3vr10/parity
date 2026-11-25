const KEY = "parity.design";

export type DesignPreferences = {
  soundEnabled: boolean;
  soundVolume: number;
  hapticsEnabled: boolean;
  typingSoundEnabled: boolean;
  shareTypingStatus: boolean;
  reducedMotionOverride: boolean | null;
  telemetryEnabled: boolean;
};

const defaults: DesignPreferences = {
  soundEnabled: false,
  soundVolume: 0.65,
  hapticsEnabled: true,
  typingSoundEnabled: true,
  shareTypingStatus: true,
  reducedMotionOverride: null,
  telemetryEnabled: true,
};

export function loadDesignPreferences(): DesignPreferences {
  try {
    const raw = localStorage.getItem(KEY);
    if (!raw) {
      return defaults;
    }
    return { ...defaults, ...JSON.parse(raw) };
  } catch {
    return defaults;
  }
}

export function saveDesignPreferences(p: Partial<DesignPreferences>) {
  const next = { ...loadDesignPreferences(), ...p };
  localStorage.setItem(KEY, JSON.stringify(next));
  window.dispatchEvent(new Event("parity-design-prefs"));
  return next;
}

export function prefersReducedMotion(): boolean {
  const p = loadDesignPreferences();
  if (p.reducedMotionOverride !== null) {
    return p.reducedMotionOverride;
  }
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}
