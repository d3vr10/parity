import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { ShareInvitePanel } from "../components/share-invite-panel";
import { notifyInviteReady, openInviteShare } from "../lib/invite-share";
import { VesperFace } from "../components/vesper/vesper-face";
import { Button } from "../components/ui/button";
import { usePendingVisual } from "../lib/use-pending-visual";
import { PageSkeleton } from "../components/parity";

export function ContactsPage() {
  const auth = useAuth();
  const [contacts, setContacts] = useState<
    {
      contact_id: string;
      partner_user_id: string;
      thread_id: string;
      partner_label?: string;
      has_avatar?: boolean;
      avatar_version?: number;
    }[]
  >([]);
  const [shareOpen, setShareOpen] = useState(false);
  const [shareUrl, setShareUrl] = useState("");
  const [loading, setLoading] = useState(true);
  const showSkeleton = usePendingVisual(loading);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    api
      .listContacts(auth.accessToken)
      .then((r) => setContacts(r.contacts))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [auth.accessToken]);

  const openShare = async () => {
    if (!auth.accessToken) {
      return;
    }
    const url = await openInviteShare(auth.accessToken);
    if (!url) {
      return;
    }
    setShareUrl(url);
    notifyInviteReady();
    setShareOpen(true);
  };

  return (
    <main className="crew-grid max-w-[640px]" style={{ gridTemplateColumns: "1fr", height: "auto", minHeight: 400 }}>
      <section className="panel list-panel" aria-labelledby="contacts-t">
        <h2 className="ptitle" id="contacts-t">
          Crew contacts <small>{contacts.length}</small>
        </h2>
        <div className="tools">
          <Button type="button" size="sm" className="w-full" onClick={() => void openShare()}>
            Invite someone
          </Button>
        </div>
        {showSkeleton ? <PageSkeleton variant="list" rows={5} includeHeader={false} /> : null}
        {!loading && contacts.length === 0 ? (
          <div className="empty" style={{ display: "block" }}>
            <b style={{ display: "block", font: "600 20px var(--font-display)", color: "var(--text)" }}>No contacts yet</b>
            Share your invite link to add someone.
          </div>
        ) : null}
        <div className="threads">
          {contacts.map((c) => {
            const label = c.partner_label ?? "Someone";
            return (
              <Link
                key={c.contact_id}
                to={`/chat/${c.thread_id}`}
                state={{ partnerUserId: c.partner_user_id }}
                className="thread"
                onClick={() => {
                  if (auth.accessToken) {
                    void api.openChat(auth.accessToken, c.thread_id);
                  }
                }}
              >
                <VesperFace
                  id={c.partner_user_id}
                  name={label}
                  hasAvatar={c.has_avatar}
                  avatarVersion={c.avatar_version}
                />
                <span className="nm">{label}</span>
                <span className="last">Open channel</span>
              </Link>
            );
          })}
        </div>
        <p className="px-[18px] py-3 text-[15px] text-muted-foreground">
          <Link to="/chat" className="text-[var(--blue)] underline-offset-2 hover:underline">
            Back to conversations
          </Link>
        </p>
      </section>
      <ShareInvitePanel open={shareOpen} onOpenChange={setShareOpen} shareUrl={shareUrl} />
    </main>
  );
}