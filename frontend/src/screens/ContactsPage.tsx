import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { AppNav, APP_SHELL_NAV_PADDING, AppPageHeader } from "../components/app-nav";
import { Shell } from "../components/shell";
import { cn } from "../lib/utils";

export function ContactsPage() {
  const auth = useAuth();
  const [contacts, setContacts] = useState<
    { contact_id: string; partner_user_id: string; thread_id: string; partner_label?: string }[]
  >([]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    api.listContacts(auth.accessToken).then((r) => setContacts(r.contacts)).catch(() => {});
  }, [auth.accessToken]);

  return (
    <Shell className={cn("gap-6", APP_SHELL_NAV_PADDING)}>
      <AppPageHeader />
      <ul className="flex flex-col gap-2">
        {contacts.map((c) => (
          <li key={c.contact_id}>
            <Link
              to={`/chat/${c.thread_id}`}
              className="block rounded-lg border border-line px-4 py-3 text-sm font-medium text-ink"
              onClick={() => {
                if (auth.accessToken) {
                  void api.openChat(auth.accessToken, c.thread_id);
                }
              }}
            >
              {c.partner_label ?? "Someone"}
            </Link>
          </li>
        ))}
      </ul>
      <AppNav />
    </Shell>
  );
}
