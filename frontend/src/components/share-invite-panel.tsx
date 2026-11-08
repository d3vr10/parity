import { useState } from "react";
import { notifyLinkCopied } from "../lib/invite-share";
import { Button } from "./ui/button";
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from "./ui/drawer";

type Props = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  shareUrl: string;
};

function intentUrl(base: string, text: string) {
  return base + encodeURIComponent(text);
}

export function ShareInvitePanel({ open, onOpenChange, shareUrl }: Props) {
  const [copied, setCopied] = useState(false);

  const canNativeShare = typeof navigator !== "undefined" && typeof navigator.share === "function";

  const shareNative = async () => {
    if (canNativeShare) {
      try {
        await navigator.share({
          title: "Parity invite",
          text: "Join me on Parity",
          url: shareUrl,
        });
        return;
      } catch {
        /* fall through */
      }
    }
    await copyLink();
  };

  const copyLink = async () => {
    await navigator.clipboard.writeText(shareUrl);
    setCopied(true);
    notifyLinkCopied();
    window.setTimeout(() => setCopied(false), 2000);
  };

  const blurb = `Join me on Parity: ${shareUrl}`;

  return (
    <Drawer open={open} onOpenChange={onOpenChange}>
      <DrawerContent className="rounded-t-[var(--radius-panel)] border-t border-border pb-[env(safe-area-inset-bottom)]">
        <DrawerHeader>
          <DrawerTitle>Share invite link</DrawerTitle>
          <DrawerDescription>Your link expires and can be reset anytime in Settings.</DrawerDescription>
        </DrawerHeader>
        <div className="flex flex-col gap-2 px-4 pb-6">
          <Button type="button" onClick={() => void shareNative()}>
            {canNativeShare ? "Share…" : "Copy link"}
          </Button>
          {canNativeShare ? (
            <Button type="button" variant="outline" onClick={() => void copyLink()}>
              {copied ? "Copied" : "Copy link"}
            </Button>
          ) : null}
          <Button type="button" variant="outline" asChild>
            <a
              href={intentUrl("https://wa.me/?text=", blurb)}
              target="_blank"
              rel="noreferrer"
            >
              WhatsApp
            </a>
          </Button>
          <Button type="button" variant="outline" asChild>
            <a href={intentUrl("https://t.me/share/url?url=", shareUrl + "&text=" + encodeURIComponent("Join me on Parity"))} target="_blank" rel="noreferrer">
              Telegram
            </a>
          </Button>
          <Button type="button" variant="outline" asChild>
            <a href={intentUrl("https://twitter.com/intent/tweet?text=", blurb)} target="_blank" rel="noreferrer">
              X
            </a>
          </Button>
          <Button type="button" variant="outline" asChild>
            <a href={intentUrl("https://www.reddit.com/submit?url=", shareUrl + "&title=" + encodeURIComponent("Join me on Parity"))} target="_blank" rel="noreferrer">
              Reddit
            </a>
          </Button>
        </div>
      </DrawerContent>
    </Drawer>
  );
}
