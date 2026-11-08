import { describe, expect, it } from "vitest";
import { parseDeadlineMs, remainingMs } from "./use-deadline-clock";

describe("deadline clock", () => {
  it("never goes negative", () => {
    expect(remainingMs(Date.now() - 5000, Date.now())).toBe(0);
  });

  it("counts remaining from an absolute instant", () => {
    const now = 1_000_000;
    expect(remainingMs(now + 2500, now)).toBe(2500);
  });

  it("parses iso deadlines", () => {
    expect(parseDeadlineMs("2026-01-01T00:00:01.000Z")).toBe(Date.parse("2026-01-01T00:00:01.000Z"));
    expect(parseDeadlineMs("nope")).toBeNull();
    expect(parseDeadlineMs(undefined)).toBeNull();
  });
});
