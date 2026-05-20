import { describe, expect, it } from "vitest";
import { computeBoardAutoScrollDelta } from "./engineering-board-scroll";

describe("computeBoardAutoScrollDelta", () => {
  it("scrolls right near the right edge", () => {
    expect(computeBoardAutoScrollDelta({ left: 0, right: 300, width: 300 }, 290)).toBeGreaterThan(0);
  });

  it("scrolls left near the left edge", () => {
    expect(computeBoardAutoScrollDelta({ left: 0, right: 300, width: 300 }, 10)).toBeLessThan(0);
  });

  it("does not scroll in the middle", () => {
    expect(computeBoardAutoScrollDelta({ left: 0, right: 300, width: 300 }, 150)).toBe(0);
  });
});
