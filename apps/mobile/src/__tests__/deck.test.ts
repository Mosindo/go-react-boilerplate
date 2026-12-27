import type { PublicProfile } from "../api/types";
import { excludeIds, mergeDeck, swipeDecision } from "../screens/discover/deck";

function profile(userId: string): PublicProfile {
  return {
    userId,
    firstName: userId,
    age: 30,
    gender: "woman",
    bio: "",
    jobTitle: "",
    relationshipGoal: "unsure",
    city: "",
    distanceKm: null,
    interests: [],
    sharedInterests: [],
    photos: [],
    isDemo: false,
    matchId: null
  };
}

describe("mergeDeck", () => {
  it("appends only new, unanswered profiles", () => {
    const deck = [profile("a"), profile("b")];
    const merged = mergeDeck(deck, [profile("b"), profile("c"), profile("d")], new Set(["d"]));
    expect(merged.map((p) => p.userId)).toEqual(["a", "b", "c"]);
  });

  it("keeps the same array when nothing changes (no re-render)", () => {
    const deck = [profile("a")];
    expect(mergeDeck(deck, [profile("a")], new Set())).toBe(deck);
  });
});

it("excludes held and answered profiles, capped and deduplicated", () => {
  const ids = excludeIds([profile("a"), profile("b")], new Set(["b", "c"]), 3);
  expect(ids).toEqual(["b", "c", "a"]);
  expect(excludeIds([], new Set(Array.from({ length: 80 }, (_, i) => `id${i}`))).length).toBe(50);
});

it("keeps excluding the deck after a long session", () => {
  const answered = new Set(Array.from({ length: 80 }, (_, i) => `id${i}`));
  const ids = excludeIds([profile("a"), profile("b")], answered);
  expect(ids).toHaveLength(50);
  expect(ids).toEqual(expect.arrayContaining(["a", "b", "id79"]));
});

describe("swipeDecision", () => {
  it("likes or passes past the distance threshold", () => {
    expect(swipeDecision(150, 0)).toBe("like");
    expect(swipeDecision(-150, 0)).toBe("pass");
  });

  it("accepts quick flicks", () => {
    expect(swipeDecision(40, 1.2)).toBe("like");
    expect(swipeDecision(-40, -1.2)).toBe("pass");
  });

  it("springs back on small moves", () => {
    expect(swipeDecision(60, 0.2)).toBeNull();
    expect(swipeDecision(10, 2)).toBeNull();
  });
});
