import { useEffect, useState } from "react";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { ShareInvitePanel } from "../components/share-invite-panel";
import { notifyInviteReady, openInviteShare } from "../lib/invite-share";
import { Shell } from "../components/shell";
import { SectionHeader, ListRow, PartnerMark, EmptyState, PageSkeleton } from "../components/parity";
import { Button } from "../components/ui/button";
import { usePendingVisual } from "../lib/use-pending-visual";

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
    <Shell className="gap-8">
      <SectionHeader
        size="page"
        title="Contacts"
        description="People you’ve added. Open chat from here anytime."
        action={
          <Button type="button" size="sm" onClick={() => void openShare()}>
            Invite
          </Button>
        }
      />
      {showSkeleton ? <PageSkeleton variant="list" rows={5} includeHeader={false} /> : null}
      {!loading && contacts.length === 0 ? (
        <EmptyState
          className="max-w-lg py-4"
          size="compact"
          title="No contacts yet"
          body="Share your invite link to add someone."
          illustration="quiet"
          action={
            <Button type="button" onClick={() => void openShare()}>
              Invite someone
            </Button>
          }
        />
      ) : null}
      {!loading && contacts.length > 0 ? (
        <div className="flex flex-col gap-1">
          {contacts.map((c) => {
            const label = c.partner_label ?? "Someone";
            return (
              <ListRow
                key={c.contact_id}
                to={`/chat/${c.thread_id}`}
                linkState={{ partnerUserId: c.partner_user_id }}
                linkOnClick={() => {
                  if (auth.accessToken) {
                    void api.openChat(auth.accessToken, c.thread_id);
                  }
                }}
                title={label}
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
      ) : null}
      <ShareInvitePanel open={shareOpen} onOpenChange={setShareOpen} shareUrl={shareUrl} />
    </Shell>
  );
}
