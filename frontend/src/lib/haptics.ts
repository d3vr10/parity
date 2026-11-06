import { loadDesignPreferences } from "./design-preferences";

export function haptic(pattern: number | number[]) {
  const prefs = loadDesignPreferences();
  if (!prefs.hapticsEnabled || !navigator.vibrate) {
    return;
  }
  navigator.vibrate(pattern);
}

export const haptics = {
  youAccept: () => haptic(12),
  matched: () => haptic([14, 40, 22]),
};
