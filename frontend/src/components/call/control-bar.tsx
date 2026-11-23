import type { EscalationUiState } from "./escalation-card";
import type { Level } from "./stage";
import { ControlBarFooter } from "./call-controls";

export type CanPropose = Record<2 | 3, { allowed: boolean; reasonCode?: string }>;

export type ControlBarProps = {
  connected: boolean;
  reconnecting: boolean;
  liked: boolean;
  modeMe: Level;
  modeThem: Level;
  canPropose: CanPropose;
  escalation: EscalationUiState;
  onPropose: (level: 2 | 3) => void;
  onCancelProposal: () => void;
  onRespond: (proposalId: string, accept: boolean) => void;
  onLowerToText: () => void;
  onLike: () => void;
  onLeave: () => void;
  onOpenLevelSheet: () => void;
  micMuted?: boolean;
  cameraOff?: boolean;
  onToggleMic?: () => void;
  onToggleCamera?: () => void;
};

export function ControlBar(props: ControlBarProps) {
  return <ControlBarFooter {...props} />;
}
