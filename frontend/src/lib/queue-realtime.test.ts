import { describe, expect, it } from "vitest";
import { mergeQueuePatch } from "./queue-realtime";

describe("mergeQueuePatch", () => {
  it("keeps an active cooldown when an idle patch omits it", () => {
    const until = new Date(Date.now() + 20_000).toISOString();
    const next = mergeQueuePatch(
      { state: "idle", decline_cooldown_until: until, decline_cooldown_retry_after_ms: 20_000 },
      { state: "idle" },
    );
    expect(next.decline_cooldown_until).toBe(until);
    expect(next.state).toBe("idle");
  });

  it("drops accept card when leaving proposed", () => {
    const next = mergeQueuePatch(
      {
        state: "proposed",
        accept_card: {
          proposal_id: "p1",
          seconds_left: 12,
          you_accepted: false,
          partner_accepted: false,
          partner_want_preset: "text",
          partner_offer_preset: "text",
        },
      },
      { state: "idle" },
    );
    expect(next.accept_card).toBeUndefined();
  });
});
