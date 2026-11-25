import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";

type SectionRefreshState = {
  refreshing: boolean;
  setRefreshing: (on: boolean) => void;
};

const SectionRefreshContext = createContext<SectionRefreshState | null>(null);

export function SectionRefreshProvider({ children }: { children: ReactNode }) {
  const [refreshing, setRefreshing] = useState(false);
  const setRefreshingStable = useCallback((on: boolean) => setRefreshing(on), []);
  const value = useMemo(
    () => ({ refreshing, setRefreshing: setRefreshingStable }),
    [refreshing, setRefreshingStable],
  );
  return <SectionRefreshContext.Provider value={value}>{children}</SectionRefreshContext.Provider>;
}

export function useSectionRefresh(): SectionRefreshState {
  const ctx = useContext(SectionRefreshContext);
  if (!ctx) {
    throw new Error("useSectionRefresh outside SectionRefreshProvider");
  }
  return ctx;
}