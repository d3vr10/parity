import { Check, CheckCheck } from "lucide-react";
import { cn } from "../lib/utils";

export function ChatReceiptTicks({
  pending,
  deliveredAt,
  readAt,
}: {
  pending?: boolean;
  deliveredAt?: string;
  readAt?: string;
}) {
  const read = Boolean(readAt);
  const delivered = read || Boolean(deliveredAt);
  const label = pending ? "Sending" : read ? "Read" : delivered ? "Delivered" : "Sent";
  return (
    <span className="ml-1.5 inline-flex translate-y-px items-center" title={label} aria-label={label}>
      {delivered ? (
        <CheckCheck className={cn("size-3.5", read ? "text-them" : "text-muted-foreground")} aria-hidden />
      ) : (
        <Check className="size-3.5 text-muted-foreground" aria-hidden />
      )}
    </span>
  );
}