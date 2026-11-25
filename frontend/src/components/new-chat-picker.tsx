import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { stationToast } from "../lib/station-toast";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { useIsMobile } from "../lib/use-media";
import { PartnerMark, EmptyState, ListRow } from "./parity";
import { Input } from "./ui/input";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "./ui/dialog";
import { Drawer, DrawerContent, DrawerDescription, DrawerHeader, DrawerTitle } from "./ui/drawer";

type Contact = {
  contact_id: string;
  partner_user_id: string;
  thread_id: string;
  partner_label?: string;
  has_avatar?: boolean;
  avatar_version?: number;
};

function contactHint(c: Contact, threads: ChatThread[]): string {
  const t = threads.find((x) => x.thread_id === c.thread_id);
  if (!t) {
    return "Hidden";
  }
  if (t.archived) {
    return "Archived";
  }
  if (t.muted) {
    return "Muted";
  }
  return "Open conversation";
}

function PickerBody({
  contacts,
  threads,
  query,
  onQuery,
  onPick,
  loading,
}: {
  contacts: Contact[];
  threads: ChatThread[];
  query: string;
  onQuery: (value: string) => void;
  onPick: (c: Contact) => void;
  loading: boolean;
}) {
  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    const rows = [...contacts].sort((a, b) =>
      (a.partner_label ?? "").localeCompare(b.partner_label ?? "", undefined, { sensitivity: "base" }),
    );
    if (!q) {
      return rows;
    }
    return rows.filter((c) => (c.partner_label ?? "someone").toLowerCase().includes(q));
  }, [contacts, query]);

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      <Input
        value={query}
        onChange={(e) => onQuery(e.target.value)}
        placeholder="Search contacts"
        autoComplete="off"
        aria-label="Search contacts"
      />
      {loading ? <p className="text-small text-muted-foreground">Loading contacts…</p> : null}
      {!loading && contacts.length === 0 ? (
        <EmptyState
          className="py-4"
          size="compact"
          title="No contacts yet"
          body="Like each other after a call, or invite someone."
          illustration="quiet"
        />
      ) : null}
      {!loading && contacts.length > 0 && filtered.length === 0 ? (
        <p className="text-small text-muted-foreground">No one matches that search.</p>
      ) : null}
      <div className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto">
        {filtered.map((c) => {
          const label = c.partner_label ?? "Someone";
          return (
            <ListRow
              key={c.contact_id}
              onClick={() => onPick(c)}
              title={label}
              subtitle={contactHint(c, threads)}
              leading={
                <PartnerMark
                  id={c.partner_user_id}
                  name={label}
                  hasAvatar={c.has_avatar}
                  avatarVersion={c.avatar_version}
                  size="md"
                />
              }
            />
          );
        })}
      </div>
      <Link
        to="/chat/contacts"
        className="press focus-ring inline-flex min-h-11 items-center justify-center rounded-[var(--radius-control)] text-small font-medium text-primary"
      >
        Manage contacts
      </Link>
    </div>
  );
}

export function NewChatPicker({
  open,
  onOpenChange,
  threads,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  threads: ChatThread[];
}) {
  const auth = useAuth();
  const navigate = useNavigate();
  const mobile = useIsMobile();
  const [contacts, setContacts] = useState<Contact[]>([]);
  const [loading, setLoading] = useState(false);
  const [query, setQuery] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!open || !auth.accessToken) {
      return;
    }
    setQuery("");
    setLoading(true);
    api
      .listContacts(auth.accessToken)
      .then((r) => setContacts(r.contacts))
      .catch(() => stationToast.error("Could not load contacts"))
      .finally(() => setLoading(false));
  }, [open, auth.accessToken]);

  const pick = async (c: Contact) => {
    if (!auth.accessToken || busy) {
      return;
    }
    setBusy(true);
    try {
      await api.openChat(auth.accessToken, c.thread_id);
      onOpenChange(false);
      navigate(`/chat/${c.thread_id}`, { state: { partnerUserId: c.partner_user_id } });
    } catch (e) {
      stationToast.error(e instanceof Error ? e.message : "Could not open chat");
    } finally {
      setBusy(false);
    }
  };

  const body = (
    <PickerBody
      contacts={contacts}
      threads={threads}
      query={query}
      onQuery={setQuery}
      onPick={(c) => void pick(c)}
      loading={loading}
    />
  );

  if (mobile) {
    return (
      <Drawer open={open} onOpenChange={onOpenChange}>
        <DrawerContent className="max-h-[85vh] rounded-t-[var(--radius-sheet)] border border-border px-4 pb-[calc(env(safe-area-inset-bottom)+1rem)]">
          <DrawerHeader className="px-0 text-left">
            <DrawerTitle className="font-display text-[23px]">New chat</DrawerTitle>
            <DrawerDescription>Pick a contact to open or resume a conversation.</DrawerDescription>
          </DrawerHeader>
          {body}
        </DrawerContent>
      </Drawer>
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[80vh] max-w-md flex-col shadow-lift">
        <DialogHeader>
          <DialogTitle className="font-display text-[23px]">New chat</DialogTitle>
          <DialogDescription>Pick a contact to open or resume a conversation.</DialogDescription>
        </DialogHeader>
        {body}
      </DialogContent>
    </Dialog>
  );
}