import { useCallback, useReducer } from "react";
import { PeerState, type ServerCallEnded, type ServerPeerState } from "../gen/parity/calls/v1/call_control_pb";
import { protobufTimestampToDate } from "../lib/protobuf-time";

export type PartnerUiStatus = "connected" | "reconnecting" | "ended";

export type CallPartnerState = {
  status: PartnerUiStatus;
  graceEndsAt: Date | null;
  likeWindowEndsAt: Date | null;
};

type Action =
  | { type: "peer"; payload: ServerPeerState }
  | { type: "ended"; payload: ServerCallEnded };

function reducer(prev: CallPartnerState, action: Action): CallPartnerState {
  switch (action.type) {
    case "peer": {
      if (prev.status === "ended") {
        return prev;
      }
      const p = action.payload;
      if (p.state === PeerState.RECONNECTING) {
        return {
          status: "reconnecting",
          graceEndsAt: protobufTimestampToDate(p.graceEndsAt),
          likeWindowEndsAt: null,
        };
      }
      return {
        status: "connected",
        graceEndsAt: null,
        likeWindowEndsAt: null,
      };
    }
    case "ended": {
      const lw = action.payload.likeWindowEndsAt;
      return {
        status: "ended",
        graceEndsAt: null,
        likeWindowEndsAt: protobufTimestampToDate(lw),
      };
    }
    default:
      return prev;
  }
}

const initial: CallPartnerState = {
  status: "connected",
  graceEndsAt: null,
  likeWindowEndsAt: null,
};

/** Pure reducer for tests — same logic as the hook. */
export function reduceCallPartnerState(prev: CallPartnerState, action: Action): CallPartnerState {
  return reducer(prev, action);
}

export function useCallPartnerStatus() {
  const [state, dispatch] = useReducer(reducer, initial);

  const onPeerState = useCallback((payload: ServerPeerState) => {
    dispatch({ type: "peer", payload });
  }, []);

  const onCallEnded = useCallback((payload: ServerCallEnded) => {
    dispatch({ type: "ended", payload });
  }, []);

  return { state, onPeerState, onCallEnded };
}
