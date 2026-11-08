import { describe, expect, it } from "vitest";
import { classifyLocal, classifyRemote, pickSendTier, type QualitySnapshot } from "./call-quality";

const base: QualitySnapshot = {
  ice: "connected",
  rttMs: 80,
  availableBps: 1_500_000,
  outboundLoss: 0,
  inboundLoss: 0,
  inboundFps: 24,
};

describe("call quality", () => {
  it("classifies a healthy link as good", () => {
    expect(classifyLocal(base)).toBe("good");
    expect(classifyRemote(base)).toBe("good");
    expect(pickSendTier("good", "good")).toBe("high");
  });

  it("drops send resolution when either side is weak", () => {
    expect(classifyLocal({ ...base, rttMs: 500 })).toBe("weak");
    expect(classifyRemote({ ...base, inboundLoss: 0.09 })).toBe("weak");
    expect(pickSendTier("weak", "good")).toBe("mid");
    expect(pickSendTier("good", "reconnecting")).toBe("low");
  });

  it("treats ice disconnect as reconnecting", () => {
    expect(classifyLocal({ ...base, ice: "disconnected" })).toBe("reconnecting");
    expect(classifyRemote({ ...base, ice: "disconnected" })).toBe("reconnecting");
  });
});
