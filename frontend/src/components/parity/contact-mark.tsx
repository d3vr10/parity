import type * as React from "react";
import { cn } from "../../lib/utils";
import { useContactPhoto } from "../../hooks/use-contact-photo";

export type ContactMarkSize = "xs" | "sm" | "md" | "lg" | "xl";
export type Presence = "online" | "away";

const SIZE_PX: Record<ContactMarkSize, number> = { xs: 24, sm: 32, md: 40, lg: 56, xl: 80 };
const DOT_CLASS: Record<ContactMarkSize, string> = {
  xs: "size-2 ring-[1.5px]",
  sm: "size-2.5 ring-2",
  md: "size-3 ring-2",
  lg: "size-3.5 ring-[2.5px]",
  xl: "size-[18px] ring-[3px]",
};

export function hueFromId(id: string): number {
  let hash = 0;
  for (const char of id) hash = (Math.imul(hash, 31) + char.charCodeAt(0)) >>> 0;
  return hash % 360;
}

type ContactMarkBaseProps = {
  size?: ContactMarkSize;
  className?: string;
};

type ContactMarkContactProps = ContactMarkBaseProps & {
  variant?: "contact";
  id: string;
  name: string;
  photoUrl?: string | null;
  presence?: Presence | null;
  decorative?: boolean;
};

type ContactMarkSomeoneProps = ContactMarkBaseProps & {
  variant: "someone";
  label?: string;
  decorative?: boolean;
};

export type ContactMarkProps = ContactMarkContactProps | ContactMarkSomeoneProps;

export function ContactMark(props: ContactMarkProps) {
  const size = props.size ?? "md";
  const px = SIZE_PX[size];

  if (props.variant === "someone") {
    const label = props.label ?? "Someone";
    return (
      <span
        role={props.decorative ? undefined : "img"}
        aria-label={props.decorative ? undefined : label}
        aria-hidden={props.decorative || undefined}
        className={cn("relative inline-flex shrink-0 text-muted-foreground", props.className)}
        style={{ width: px, height: px }}
      >
        <svg viewBox="0 0 48 48" width={px} height={px} aria-hidden>
          <circle cx="24" cy="24" r="20" className="fill-muted/60" />
          <circle
            cx="24"
            cy="24"
            r="20"
            fill="none"
            stroke="currentColor"
            strokeWidth={size === "xs" ? 2.4 : 1.6}
            strokeDasharray="4 3.2"
            strokeLinecap="round"
          />
        </svg>
      </span>
    );
  }

  const { id, name, presence, decorative, photoUrl } = props;
  const hue = hueFromId(id);
  const initial = name.trim().charAt(0).toUpperCase() || "?";
  const back = `oklch(var(--mark-back-l) var(--mark-back-c) ${hue})`;
  const front = `oklch(var(--mark-front-l) var(--mark-front-c) ${(hue + 24) % 360})`;
  const presenceLabel = presence === "online" ? "online" : presence === "away" ? "away" : null;

  return (
    <span
      role={decorative ? undefined : "img"}
      aria-label={decorative ? undefined : presenceLabel ? `${name}, ${presenceLabel}` : name}
      aria-hidden={decorative || undefined}
      className={cn("relative inline-flex shrink-0", props.className)}
      style={{ width: px, height: px }}
    >
      {photoUrl ? (
        <img
          src={photoUrl}
          alt=""
          className="size-full overflow-hidden rounded-full object-cover"
          draggable={false}
        />
      ) : (
        <svg viewBox="0 0 48 48" width={px} height={px} aria-hidden>
          <circle cx="18.5" cy="18.5" r="15" style={{ fill: back }} />
          <circle cx="29.5" cy="29.5" r="15" style={{ fill: front }} />
          {size !== "xs" && (
            <text
              x="29.5"
              y="30"
              textAnchor="middle"
              dominantBaseline="central"
              className="font-display"
              style={{ fill: "var(--mark-ink)", fontSize: 15, fontWeight: 650 }}
            >
              {initial}
            </text>
          )}
        </svg>
      )}
      {presence && (
        <span
          aria-hidden
          className={cn(
            "absolute bottom-0 right-0 rounded-full ring-card",
            DOT_CLASS[size],
            presence === "online" ? "bg-them" : "border-2 border-muted-foreground bg-card",
          )}
        />
      )}
    </span>
  );
}

export function PartnerMark({
  id,
  name,
  hasAvatar,
  avatarVersion,
  size = "md",
  decorative = true,
}: {
  id: string;
  name: string;
  hasAvatar?: boolean;
  avatarVersion?: number;
  size?: ContactMarkSize;
  decorative?: boolean;
}) {
  const photoUrl = useContactPhoto(id, hasAvatar, avatarVersion);
  return <ContactMark id={id} name={name} photoUrl={photoUrl} size={size} decorative={decorative} />;
}

export function ContactMarkPair({ children, className }: { children: React.ReactNode; className?: string }) {
  return <span className={cn("inline-flex items-center -space-x-2", className)}>{children}</span>;
}
