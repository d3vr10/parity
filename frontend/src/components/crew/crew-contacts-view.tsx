import { MessageCircleIcon, PlusIcon, SearchIcon, Trash2Icon } from "lucide-react";
import { useMemo, type RefObject } from "react";
import { VesperFace } from "../vesper/vesper-face";
import { cn } from "../../lib/utils";

export type CrewContact = {
  contact_id: string;
  partner_user_id: string;
  thread_id: string;
  partner_label?: string;
  has_avatar?: boolean;
  avatar_version?: number;
};

export function CrewContactsView({
  contacts,
  query,
  onQueryChange,
  onInvite,
  onMessage,
  onRemove,
  searchRef,
}: {
  contacts: CrewContact[];
  query: string;
  onQueryChange: (q: string) => void;
  onInvite: () => void;
  onRemove: (c: CrewContact, trigger: HTMLElement) => void;
  onMessage: (c: CrewContact) => void;
  searchRef?: RefObject<HTMLInputElement | null>;
}) {
  const q = query.trim().toLowerCase();
  const filtered = useMemo(() => {
    if (!q) {
      return contacts;
    }
    return contacts.filter((c) => (c.partner_label ?? "").toLowerCase().includes(q));
  }, [contacts, q]);

  const peopleLabel = contacts.length === 1 ? "1 person" : `${contacts.length} people`;

  return (
    <main className={cn("contacts", contacts.length === 0 && "is-empty")} aria-labelledby="ct-t">
      <section className="panel">
        <h2 className="ptitle" id="ct-t">
          Crew contacts <small>{peopleLabel}</small>
        </h2>
        <div className="ctools">
          <div className="field">
            <div className="box">
              <SearchIcon className="ico" aria-hidden strokeWidth={1.6} />
              <input
                ref={searchRef}
                type="search"
                value={query}
                onChange={(e) => onQueryChange(e.target.value)}
                placeholder="Search contacts"
                aria-label="Search contacts"
                autoComplete="off"
              />
            </div>
          </div>
          <button type="button" className="btn sm" onClick={onInvite}>
            <PlusIcon className="ico" aria-hidden strokeWidth={1.6} />
            <span className="lbl">Invite someone</span>
          </button>
        </div>

        <div id="clist">
          {filtered.map((c) => {
            const label = c.partner_label ?? "Someone";
            return (
              <div className="crow" key={c.contact_id} data-id={c.partner_user_id}>
                <VesperFace
                  id={c.partner_user_id}
                  name={label}
                  hasAvatar={c.has_avatar}
                  avatarVersion={c.avatar_version}
                  className="face"
                />
                <span className="nm">{label}</span>
                <div className="ra">
                  <button
                    type="button"
                    className="btn ghost sm"
                    aria-label={`Message ${label}`}
                    onClick={() => onMessage(c)}
                  >
                    <MessageCircleIcon className="ico" aria-hidden strokeWidth={1.6} />
                    <span className="lbl">Message</span>
                  </button>
                  <button
                    type="button"
                    className="btn ghost sm"
                    aria-label={`Remove ${label}`}
                    style={{ color: "var(--alert)" }}
                    onClick={(e) => onRemove(c, e.currentTarget)}
                  >
                    <Trash2Icon className="ico" aria-hidden strokeWidth={1.6} />
                    <span className="lbl">Remove</span>
                  </button>
                </div>
                <span className="sub2">Crew contact</span>
              </div>
            );
          })}
          {contacts.length > 0 && filtered.length === 0 ? (
            <div className="cempty" style={{ display: "block" }}>
              <b>No match</b>
              Try another name.
            </div>
          ) : null}
        </div>

        <div className="cempty">
          <b>No contacts yet</b>
          Keep someone after a channel, or share your invite link to add them.
          <br />
          <button type="button" className="btn sm" onClick={onInvite}>
            Invite someone
          </button>
        </div>

        <p className="cnote">
          Removing a contact ends the chat for both of you. They are not told. You can match again later.
        </p>
      </section>
    </main>
  );
}