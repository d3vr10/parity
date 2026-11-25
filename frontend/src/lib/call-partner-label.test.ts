import { describe, expect, it } from "vitest";
import { parseMediaPermissionDenied } from "./call-partner-label";

describe("parseMediaPermissionDenied", () => {
  it("detects camera denial for video level", () => {
    expect(parseMediaPermissionDenied("Permission denied", "full")).toBe("camera");
  });

  it("detects microphone denial for voice level", () => {
    expect(parseMediaPermissionDenied("NotAllowedError: denied", "voice")).toBe("microphone");
  });

  it("returns null for unrelated errors", () => {
    expect(parseMediaPermissionDenied("ICE failed", "full")).toBeNull();
  });
});