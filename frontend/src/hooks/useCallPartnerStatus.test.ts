import { create } from "@bufbuild/protobuf";
import { TimestampSchema } from "@bufbuild/protobuf/wkt";
import { describe, expect, it } from "vitest";
import {
  PeerState,
  ServerCallEndedSchema,
  ServerPeerStateSchema,
} from "../gen/parity/calls/v1/call_control_pb";
import { reduceCallPartnerState, type CallPartnerState } from "./useCallPartnerStatus";

const initial: CallPartnerState = {
  status: "connected",
  graceEndsAt: null,
  likeWindowEndsAt: null,
};

describe("reduceCallPartnerState", () => {
  it("reconnecting then connected", () => {
    const g = new Date("2026-01-01T12:00:08Z");
    let s = reduceCallPartnerState(initial, {
      type: "peer",
      payload: create(ServerPeerStateSchema, {
        state: PeerState.RECONNECTING,
        graceEndsAt: create(TimestampSchema, {
          seconds: BigInt(Math.floor(g.getTime() / 1000)),
          nanos: 0,
        }),
      }),
    });
    expect(s.status).toBe("reconnecting");
    expect(s.graceEndsAt?.getTime()).toBe(g.getTime());
    s = reduceCallPartnerState(s, {
      type: "peer",
      payload: create(ServerPeerStateSchema, {
        state: PeerState.CONNECTED,
      }),
    });
    expect(s.status).toBe("connected");
    expect(s.graceEndsAt).toBeNull();
  });

  it("ignores peer churn after the channel ended", () => {
    const lw = new Date("2026-01-01T12:05:00Z");
    const ended = reduceCallPartnerState(initial, {
      type: "ended",
      payload: create(ServerCallEndedSchema, {
        likeWindowEndsAt: create(TimestampSchema, {
          seconds: BigInt(Math.floor(lw.getTime() / 1000)),
          nanos: 0,
        }),
      }),
    });
    const after = reduceCallPartnerState(ended, {
      type: "peer",
      payload: create(ServerPeerStateSchema, {
        state: PeerState.RECONNECTING,
        graceEndsAt: create(TimestampSchema, {
          seconds: BigInt(Math.floor(lw.getTime() / 1000)),
          nanos: 0,
        }),
      }),
    });
    expect(after).toBe(ended);
    expect(after.status).toBe("ended");
  });

  it("ended carries like window when present", () => {
    const lw = new Date("2026-01-01T12:05:00Z");
    const s = reduceCallPartnerState(initial, {
      type: "ended",
      payload: create(ServerCallEndedSchema, {
        likeWindowEndsAt: create(TimestampSchema, {
          seconds: BigInt(Math.floor(lw.getTime() / 1000)),
          nanos: 0,
        }),
      }),
    });
    expect(s.status).toBe("ended");
    expect(s.likeWindowEndsAt?.getTime()).toBe(lw.getTime());
  });
});
