import { useEffect, useState } from "react";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";

export function useContactPhoto(userId: string | undefined, hasAvatar?: boolean, version?: number) {
  const auth = useAuth();
  const [url, setUrl] = useState<string | null>(null);

  useEffect(() => {
    if (!auth.accessToken || !userId || !hasAvatar) {
      setUrl(null);
      return;
    }
    let objectUrl: string | null = null;
    let cancelled = false;
    void api.fetchAvatarBlob(auth.accessToken, userId, version).then((blob) => {
      if (cancelled || !blob) {
        return;
      }
      objectUrl = URL.createObjectURL(blob);
      setUrl(objectUrl);
    });
    return () => {
      cancelled = true;
      if (objectUrl) {
        URL.revokeObjectURL(objectUrl);
      }
    };
  }, [auth.accessToken, userId, hasAvatar, version]);

  return url;
}
