import { test } from "node:test";
import assert from "node:assert/strict";
import { formatConversationTime, formatDistance, formatRelative } from "../format.ts";
import { mergeUnique, move } from "../collections.ts";

test("distance is shown approximately", () => {
  assert.equal(formatDistance(null), null);
  assert.equal(formatDistance(1), "À moins de 1 km");
  assert.equal(formatDistance(15), "À 15 km");
});

test("conversation timestamps", () => {
  const now = new Date(2026, 2, 12, 18, 0);
  assert.equal(formatConversationTime(new Date(2026, 2, 12, 9, 5).toISOString(), now), "09:05");
  assert.equal(formatConversationTime(new Date(2026, 2, 11, 23, 0).toISOString(), now), "Hier");
  assert.equal(formatConversationTime(new Date(2026, 0, 2).toISOString(), now), "02/01/2026");
});

test("relative time", () => {
  const now = new Date("2026-01-01T12:00:00Z");
  assert.equal(formatRelative("2026-01-01T11:59:30Z", now), "à l'instant");
  assert.equal(formatRelative("2026-01-01T11:50:00Z", now), "il y a 10 min");
  assert.equal(formatRelative("2025-12-30T12:00:00Z", now), "il y a 2 j");
});

test("mergeUnique keeps order and skips seen/excluded keys", () => {
  const merged = mergeUnique([{ id: "a" }], [{ id: "a" }, { id: "b" }, { id: "c" }], (x) => x.id, new Set(["c"]));
  assert.deepEqual(
    merged.map((x) => x.id),
    ["a", "b"]
  );
});

test("move reorders immutably", () => {
  const list = ["a", "b", "c"];
  assert.deepEqual(move(list, 2, 0), ["c", "a", "b"]);
  assert.deepEqual(list, ["a", "b", "c"]);
  assert.equal(move(list, 5, 0), list);
});
