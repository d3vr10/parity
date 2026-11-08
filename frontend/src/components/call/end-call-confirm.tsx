import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "../ui/dialog";
import { Button } from "../ui/button";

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
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-sm text-center shadow-lift">
        <DialogHeader className="text-center sm:text-center">
          <DialogTitle className="font-display text-display-md">End this call?</DialogTitle>
          <DialogDescription>
            The call will stop for both of you. You'll have two minutes to like or pass.
          </DialogDescription>
        </DialogHeader>
        <div className="mt-5 grid grid-cols-2 gap-3">
          <Button variant="outline" className="h-12" onClick={() => onOpenChange(false)}>
            Keep talking
          </Button>
          <Button variant="destructive" className="h-12" onClick={onConfirm}>
            End call
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
