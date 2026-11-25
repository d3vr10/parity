import * as React from "react";

export type Theme = "vesper" | "ember" | "discreet";

type ThemeContextValue = {
  theme: Theme;
  setTheme: (theme: Theme) => void;
};

const ThemeContext = React.createContext<ThemeContextValue | null>(null);

const STORAGE_KEYS = ["parity-theme", "parity.theme"] as const;
const THEME_COLORS: Record<Theme, string> = {
  vesper: "#060a14",
  ember: "#0b0706",
  discreet: "#0c0d10",
};

function normalizeStored(raw: string | null): Theme | null {
  if (raw === "vesper" || raw === "ember" || raw === "discreet") {
    return raw;
  }
  if (raw === "light" || raw === "dark") {
    return "vesper";
  }
  return null;
}

function readStoredTheme(): Theme | null {
  try {
    for (const key of STORAGE_KEYS) {
      const v = normalizeStored(localStorage.getItem(key));
      if (v) {
        return v;
      }
    }
  } catch {
    /* ignore */
  }
  return null;
}

function readInitialTheme(): Theme {
  if (typeof document === "undefined") {
    return "vesper";
  }
  const ds = document.documentElement.dataset.theme;
  if (ds === "vesper" || ds === "ember" || ds === "discreet") {
    return ds;
  }
  return "vesper";
}

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [theme, setThemeState] = React.useState<Theme>(() => readStoredTheme() ?? readInitialTheme());

  React.useEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = theme;
    root.style.colorScheme = "dark";
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", THEME_COLORS[theme]);
    try {
      localStorage.setItem(STORAGE_KEYS[0], theme);
    } catch {
      /* Storage can be unavailable in private modes; the attribute still applies. */
    }
  }, [theme]);

  const setTheme = React.useCallback((t: Theme) => {
    setThemeState(t);
  }, []);

  const value = React.useMemo<ThemeContextValue>(() => ({ theme, setTheme }), [theme, setTheme]);

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme() {
  const ctx = React.useContext(ThemeContext);
  if (!ctx) {
    throw new Error("useTheme must be used inside <ThemeProvider>");
  }
  return ctx;
}

/** @deprecated Use setTheme with vesper / ember / discreet. */
export function useLegacyThemeToggle() {
  const { theme, setTheme } = useTheme();
  const toggleTheme = React.useCallback(() => {
    const order: Theme[] = ["vesper", "ember", "discreet"];
    const i = order.indexOf(theme);
    setTheme(order[(i + 1) % order.length]!);
  }, [theme, setTheme]);
  return { theme, toggleTheme };
}