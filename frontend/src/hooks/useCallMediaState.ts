import { useCallback, useState } from "react";
import { api, type CallMediaState } from "../api/client";

export function useCallMediaState(token: string | undefined, callId: string | undefined) {
  const [state, setState] = useState<CallMediaState | null>(null);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    if (!token || !callId) {
      return;
    }
    try {
      const s = await api.getCallMediaState(token, callId);
      setState(s);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }, [token, callId]);

  const applyServerMediaState = useCallback((s: CallMediaState) => {
    setState(s);
    setError(null);
  }, []);

  return { state, error, refresh, applyServerMediaState };
}
