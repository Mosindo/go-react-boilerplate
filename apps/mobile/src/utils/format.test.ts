import assert from "node:assert/strict";
import { test } from "node:test";
import { dedupeBy, formatDistance, formatListTime, formatMessageTime, truncate } from "./format";

test("formatDistance rounds and never reveals sub-kilometre precision", () => {
  assert.equal(formatDistance(null), null);
  assert.equal(formatDistance(0.3), "Less than 1 km away");
  assert.equal(formatDistance(1), "Less than 1 km away");
  assert.equal(formatDistance(3.6), "~4 km away");
});

test("formatListTime picks a compact label", () => {
  const now = new Date(2026, 2, 12, 15, 0);
  assert.equal(formatListTime(new Date(2026, 2, 12, 9, 5).toISOString(), now), "09:05");
  assert.equal(formatListTime(new Date(2026, 2, 11, 9, 5).toISOString(), now), "Yesterday");
  assert.equal(formatListTime(new Date(2026, 2, 9, 9, 5).toISOString(), now), "Mon");
  assert.equal(formatListTime(new Date(2026, 0, 2, 9, 5).toISOString(), now), "2 Jan");
  assert.equal(formatListTime("not a date", now), "");
});

test("formatMessageTime adds the day for older messages", () => {
  const now = new Date(2026, 2, 12, 15, 0);
  assert.equal(formatMessageTime(new Date(2026, 2, 12, 14, 1).toISOString(), now), "14:01");
  assert.equal(formatMessageTime(new Date(2026, 2, 11, 8, 30).toISOString(), now), "Yesterday · 08:30");
});

test("truncate and dedupeBy", () => {
  assert.equal(truncate("hello", 10), "hello");
  assert.equal(truncate("hello world", 6), "hello…");
  assert.deepEqual(
    dedupeBy([{ id: "a" }, { id: "b" }, { id: "a" }], (item) => item.id),
    [{ id: "a" }, { id: "b" }]
  );
});
