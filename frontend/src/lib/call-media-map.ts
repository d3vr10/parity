import type { CallMediaState } from "../api/client";
import type { ServerMediaState } from "../gen/parity/calls/v1/call_control_pb";

/** Map protobuf ServerMediaState to REST-shaped CallMediaState for shared hooks/UI. */
export function serverMediaToCallState(s: ServerMediaState): CallMediaState {
  const can: NonNullable<CallMediaState["can_propose"]> = {};
  for (const [k, v] of Object.entries(s.canPropose)) {
    can[k] = { allowed: v.allowed, reason_code: v.reasonCode || undefined };
  }
  return {
    version: s.version,
    my_send: s.mySend,
    my_recv: s.myRecv,
    partner_send: s.partnerSend,
    partner_recv: s.partnerRecv,
    effective_out: s.effectiveOut,
    effective_in: s.effectiveIn,
    can_propose: can,
  };
}
