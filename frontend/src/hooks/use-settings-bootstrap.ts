import { useEffect, useState } from "react";
import {
  getCachedSettingsBootstrap,
  loadSettingsBootstrap,
  type SettingsBootstrap,
} from "../lib/settings-data-cache";
import { useSectionRefresh } from "../SectionRefreshContext";

export function useSettingsBootstrap(token: string | null, userId: string | undefined) {
  const [data, setData] = useState<SettingsBootstrap | null>(() =>
    token && userId ? getCachedSettingsBootstrap() : null,
  );
  const [ready, setReady] = useState(() => Boolean(data));
  const { setRefreshing } = useSectionRefresh();

  useEffect(() => {
    if (!token || !userId) {
      setReady(true);
      return;
    }
    const hadCache = Boolean(getCachedSettingsBootstrap());
    if (hadCache) {
      setRefreshing(true);
    }
    let cancelled = false;
    void loadSettingsBootstrap(token, userId)
      .then((next) => {
        if (!cancelled) {
          setData(next);
        }
      })
      .finally(() => {
        if (!cancelled) {
          setReady(true);
          setRefreshing(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [token, userId, setRefreshing]);

  return { data, ready };
}