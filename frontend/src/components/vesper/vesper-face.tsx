import { hueFromId } from "../parity/contact-mark";
import { useContactPhoto } from "../../hooks/use-contact-photo";
import { cn } from "../../lib/utils";

/** Solid disk fill for Vesper `.face` initials (matches home/crew demo). */
export function faceFillFromId(id: string): string {
  const hue = hueFromId(id);
  return `hsl(${hue} 58% 52%)`;
}

export function VesperFace({
  id,
  name,
  hasAvatar,
  avatarVersion,
  online,
  className,
}: {
  id: string;
  name: string;
  hasAvatar?: boolean;
  avatarVersion?: number;
  online?: boolean;
  className?: string;
}) {
  const photoUrl = useContactPhoto(id, hasAvatar, avatarVersion);
  const initial = (name.trim()[0] ?? "?").toUpperCase();
  return (
    <span
      className={cn("face", online && "on", className)}
      style={{ background: photoUrl ? undefined : faceFillFromId(id) }}
      aria-hidden
    >
      {photoUrl ? (
        <img
          src={photoUrl}
          alt=""
          className="size-full rounded-full object-cover"
          loading="lazy"
          decoding="async"
        />
      ) : (
        initial
      )}
    </span>
  );
}