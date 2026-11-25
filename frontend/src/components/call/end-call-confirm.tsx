import { Button } from "../ui/button";
import { VesperVeil } from "./vesper-veil";

export function EndCallConfirm({
  open,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}) {
  return (
    <VesperVeil open={open} onClose={() => onOpenChange(false)} labelledBy="en-t">
      <div className="dialog">
        <h2 id="en-t">End this channel?</h2>
        <p>You will both get a moment to decide whether to keep each other as crew.</p>
        <div className="acts">
          <Button variant="ghost" size="sm" onClick={() => onOpenChange(false)}>
            Stay
          </Button>
          <Button variant="destructive" size="sm" onClick={onConfirm}>
            End channel
          </Button>
        </div>
      </div>
    </VesperVeil>
  );
}