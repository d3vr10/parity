import { useEffect, useRef } from "react";
import { VesperVeil } from "../call/vesper-veil";

export function RemoveContactDialog({
  open,
  partnerName,
  busy,
  onKeep,
  onRemove,
}: {
  open: boolean;
  partnerName: string;
  busy?: boolean;
  onKeep: () => void;
  onRemove: () => void;
}) {
  const keepRef = useRef<HTMLButtonElement>(null);
  const titleId = "crew-remove-t";
  const descId = "crew-remove-d";

  useEffect(() => {
    if (open) {
      keepRef.current?.focus();
    }
  }, [open]);

  return (
    <VesperVeil open={open} onClose={onKeep} labelledBy={titleId} describedBy={descId}>
      <div className="sheet">
        <h2 id={titleId}>
          Remove {partnerName}?
        </h2>
        <p id={descId}>
          They will not be told you removed them. You can match again later, but this chat will end for both of you.
        </p>
        <div className="acts" style={{ justifyContent: "stretch" }}>
          <button
            ref={keepRef}
            type="button"
            className="btn ghost sm"
            disabled={busy}
            onClick={onKeep}
          >
            Keep contact
          </button>
          <button type="button" className="btn danger sm" disabled={busy} onClick={() => void onRemove()}>
            Remove
          </button>
        </div>
      </div>
    </VesperVeil>
  );
}