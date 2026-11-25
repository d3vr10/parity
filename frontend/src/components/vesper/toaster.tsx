import { CircleCheck, Info, OctagonAlert, TriangleAlert } from "lucide-react";
import type { CSSProperties } from "react";
import { Toaster as Sonner } from "sonner";

/**
 * Station notice toasts. Visuals live in `vesper/station.css` (`.vt*`), shared with the design demo.
 * `unstyled` keeps sonner's stacking and swipe behaviour but drops its own look.
 */
const iconProps = { strokeWidth: 1.6, strokeLinecap: "square" as const, "aria-hidden": true };

export function Toaster() {
  return (
    <Sonner
      position="bottom-center"
      offset={{ bottom: 80 }}
      mobileOffset={{ bottom: 88, left: 16, right: 16 }}
      duration={2800}
      visibleToasts={3}
      style={{ "--width": "min(440px, calc(100vw - 32px))" } as CSSProperties}
      icons={{
        success: <CircleCheck {...iconProps} />,
        info: <Info {...iconProps} />,
        warning: <TriangleAlert {...iconProps} />,
        error: <OctagonAlert {...iconProps} />,
      }}
      toastOptions={{
        unstyled: true,
        classNames: {
          toast: "vt",
          icon: "vt-ico",
          content: "vt-body",
          title: "vt-title",
          description: "vt-desc",
          actionButton: "vt-act",
          cancelButton: "vt-act",
        },
      }}
    />
  );
}
