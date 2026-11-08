import { describe, expect, it } from "vitest";
import { clearRemoteVideoElement } from "./webrtc-call";

describe("clearRemoteVideoElement", () => {
  it("nulls srcObject and calls load when present", () => {
    const el = {
      srcObject: {} as MediaProvider | null,
      load: () => {},
    };
    clearRemoteVideoElement(el as unknown as HTMLVideoElement);
    expect(el.srcObject).toBeNull();
  });
});
