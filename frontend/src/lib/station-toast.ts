import { toast as sonner } from "sonner";

export type StationToastType = "info" | "success" | "warning" | "error";

export type StationToastAction = {
  label: string;
  onClick: () => void;
};

export type StationToastOptions = {
  type?: StationToastType;
  description?: string;
  action?: StationToastAction;
  duration?: number;
};

/** Matches `station-toasts.html` / `station.js` dwell times. */
const DURATION_MS: Record<StationToastType, number> = {
  info: 2800,
  success: 2800,
  warning: 2800,
  error: 5200,
};

type StationToastOpts = Omit<StationToastOptions, "type">;

function sonnerOpts(type: StationToastType, opts?: StationToastOpts) {
  return {
    description: opts?.description,
    duration: opts?.duration ?? DURATION_MS[type],
    action: opts?.action
      ? { label: opts.action.label, onClick: opts.action.onClick }
      : undefined,
  };
}

function emit(type: StationToastType, message: string, opts?: StationToastOpts) {
  const common = sonnerOpts(type, opts);
  switch (type) {
    case "success":
      return sonner.success(message, common);
    case "warning":
      return sonner.warning(message, common);
    case "error":
      return sonner.error(message, common);
    default:
      return sonner(message, common);
  }
}

/**
 * Vesper station notices (see `docs/design/station-toasts.html`). Decisions belong in dialogs, not toasts.
 */
export const stationToast = Object.assign(
  (message: string, opts?: StationToastOptions) => emit(opts?.type ?? "info", message, opts),
  {
    info: (message: string, opts?: StationToastOpts) => emit("info", message, opts),
    success: (message: string, opts?: StationToastOpts) => emit("success", message, opts),
    warning: (message: string, opts?: StationToastOpts) => emit("warning", message, opts),
    error: (message: string, opts?: StationToastOpts) => emit("error", message, opts),
  },
);