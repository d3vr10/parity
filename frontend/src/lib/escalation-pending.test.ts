import { describe, expect, it } from "vitest";
import type { ServerProposalReceived, ServerProposalResolved } from "../gen/parity/calls/v1/call_control_pb";
import { EscalationKind, ProposalOutcome } from "../gen/parity/calls/v1/call_control_pb";

/** Mirrors useCallEscalation pending resolution rules (pure, for tests). */
function reducePending(
  cur: { proposalId: string } | null,
  ev: { type: "recv"; p: ServerProposalReceived } | { type: "res"; p: ServerProposalResolved },
): { proposalId: string } | null {
  if (ev.type === "recv") {
    return {
      proposalId: ev.p.proposalId,
    };
  }
  if (cur?.proposalId === ev.p.proposalId) {
    return null;
  }
  return cur;
}

describe("escalation pending state", () => {
  it("clears pending on resolved for same id", () => {
    const pending = reducePending(null, {
      type: "recv",
      p: { proposalId: "a", kind: EscalationKind.BOTH, level: 3 } as ServerProposalReceived,
    });
    expect(pending?.proposalId).toBe("a");
    const after = reducePending(pending, {
      type: "res",
      p: { proposalId: "a", outcome: ProposalOutcome.DECLINED } as ServerProposalResolved,
    });
    expect(after).toBeNull();
  });

  it("keeps pending on resolved for different id", () => {
    const pending = reducePending(null, {
      type: "recv",
      p: { proposalId: "a", kind: EscalationKind.BOTH, level: 2 } as ServerProposalReceived,
    });
    const after = reducePending(pending, {
      type: "res",
      p: { proposalId: "b", outcome: ProposalOutcome.EXPIRED } as ServerProposalResolved,
    });
    expect(after?.proposalId).toBe("a");
  });
});
