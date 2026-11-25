import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { Shell, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "../components/ui/dialog";
import { clearPendingInviteToken, setPendingInviteToken } from "../lib/pending-invite";

export function InviteLinkPage() {
  const { token = "" } = useParams<{ token: string }>();
  const auth = useAuth();
  const navigate = useNavigate();
  const [message, setMessage] = useState("A Parity member invited you to connect.");
  const [displayName, setDisplayName] = useState<string | null>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [doneOpen, setDoneOpen] = useState(false);
  const [partnerUsername, setPartnerUsername] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!token) {
      return;
    }
    api.previewInvite(token).then((r) => {
      setMessage(r.message);
      setDisplayName(r.inviter_display_name ?? null);
    });
  }, [token]);

  const redeem = async () => {
    if (!auth.accessToken || !token) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const r = await api.redeemInvite(auth.accessToken, token);
      setPartnerUsername(r.partner_username);
      clearPendingInviteToken();
      setConfirmOpen(false);
      setDoneOpen(true);
    } catch {
      setError("This invite is no longer available.");
      setConfirmOpen(false);
    } finally {
      setBusy(false);
    }
  };

  const startSignup = () => {
    sessionStorage.setItem("parity.pending_invite_token", token);
    navigate("/", { replace: true, state: { inviteToken: token } });
  };

  return (
    <Shell className="justify-center gap-8">
      <div className="space-y-2 text-center">
        <Wordmark />
        <p className="text-muted-foreground">{message}</p>
        {displayName ? <p className="text-sm font-medium text-foreground">{displayName}</p> : null}
      </div>
      {error ? <p className="text-center text-sm text-destructive">{error}</p> : null}
      {!auth.loading && !auth.accessToken ? (
        <div className="flex flex-col gap-3">
          <Button type="button" onClick={startSignup}>
            Continue to sign up
          </Button>
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setPendingInviteToken(token);
              navigate("/");
            }}
          >
            Already have a passkey? Sign in
          </Button>
        </div>
      ) : (
        <Button
          type="button"
          disabled={busy || !auth.accessToken}
          onClick={() => setConfirmOpen(true)}
        >
          Add to contacts
        </Button>
      )}
      <Dialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Add this contact?</DialogTitle>
            <DialogDescription>
              {message}
              {displayName ? ` (${displayName})` : ""} If you continue, we will add each other as contacts.
            </DialogDescription>
          </DialogHeader>
          <div className="mt-4 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <Button type="button" variant="outline" disabled={busy} onClick={() => setConfirmOpen(false)}>
              Cancel
            </Button>
            <Button type="button" disabled={busy} onClick={() => void redeem()}>
              Confirm
            </Button>
          </div>
        </DialogContent>
      </Dialog>
      <Dialog open={doneOpen} onOpenChange={setDoneOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>You are connected</DialogTitle>
            <DialogDescription>
              {partnerUsername
                ? `You and ${partnerUsername} are now contacts.`
                : "You are now contacts."}
            </DialogDescription>
          </DialogHeader>
          <Button type="button" onClick={() => navigate("/chat/contacts", { replace: true })}>
            View contacts
          </Button>
        </DialogContent>
      </Dialog>
    </Shell>
  );
}
