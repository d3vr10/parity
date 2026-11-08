import { useCallback, useMemo, useState, type MutableRefObject } from "react";
import {
  EscalationKind,
  LowerDirection,
  type ServerProposalReceived,
  type ServerProposalResolved,
} from "../gen/parity/calls/v1/call_control_pb";
import type { CallMediaState } from "../api/client";
import type { CallConnection } from "../lib/webrtc-call";

export type PendingProposal = {
  proposalId: string;
  kind: EscalationKind;
  level: number;
  /** Empty when unknown; partner should match this to profile id to show accept UI. */
  proposerUserId: string;
};

export function useCallEscalation(
  connRef: MutableRefObject<CallConnection | null>,
  mediaState: CallMediaState | null,
) {
  const [pending, setPending] = useState<PendingProposal | null>(null);
  const [lastResolved, setLastResolved] = useState<ServerProposalResolved | null>(null);

  const onProposalReceived = useCallback((p: ServerProposalReceived) => {
    setPending({
      proposalId: p.proposalId,
      kind: p.kind,
      level: p.level,
      proposerUserId: p.proposerUserId ?? "",
    });
  }, []);

  const onProposalResolved = useCallback((p: ServerProposalResolved) => {
    setLastResolved(p);
    setPending((cur) => (cur?.proposalId === p.proposalId ? null : cur));
  }, []);

  const propose = useCallback((kind: EscalationKind, level: number) => {
    connRef.current?.proposeEscalation(kind, level);
  }, [connRef]);

  const respond = useCallback((proposalId: string, accept: boolean) => {
    connRef.current?.respondToProposal(proposalId, accept);
  }, [connRef]);

  const cancel = useCallback((proposalId: string) => {
    connRef.current?.cancelProposal(proposalId);
  }, [connRef]);

  const lower = useCallback((direction: LowerDirection, level: number) => {
    connRef.current?.lowerMedia(direction, level);
  }, [connRef]);

  const canPropose = useMemo(() => {
    const m = mediaState?.can_propose;
    if (!m) {
      return { 2: { allowed: false }, 3: { allowed: false } } as CallMediaState["can_propose"];
    }
    return m;
  }, [mediaState?.can_propose]);

  return {
    propose,
    respond,
    cancel,
    lower,
    pending,
    canPropose,
    lastResolved,
    onProposalReceived,
    onProposalResolved,
  };
}
