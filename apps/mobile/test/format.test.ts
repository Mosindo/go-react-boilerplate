import assert from "node:assert/strict";
import { test } from "node:test";
import { formatDay, formatDistance, formatRelative, isSameDay } from "../src/lib/format.ts";

test("formatDistance never reveals sub-kilometre precision", () => {
  assert.equal(formatDistance(null), null);
  assert.equal(formatDistance(1), "À moins de 2 km");
  assert.equal(formatDistance(12), "À 12 km");
});

test("formatRelative buckets times", () => {
  const now = new Date(2026, 5, 15, 14, 0, 0);
  assert.equal(formatRelative(new Date(2026, 5, 15, 13, 59, 40).toISOString(), now), "à l'instant");
  assert.equal(formatRelative(new Date(2026, 5, 15, 13, 50).toISOString(), now), "10 min");
  assert.equal(formatRelative(new Date(2026, 5, 15, 9, 5).toISOString(), now), "09:05");
  assert.equal(formatRelative(new Date(2026, 5, 14, 22, 0).toISOString(), now), "hier");
  assert.equal(formatRelative(new Date(2026, 4, 2, 10, 0).toISOString(), now), "02/05");
});

test("formatDay and isSameDay", () => {
  const now = new Date(2026, 5, 15, 14, 0, 0);
  assert.equal(formatDay(new Date(2026, 5, 15, 8).toISOString(), now), "Aujourd'hui");
  assert.equal(formatDay(new Date(2026, 5, 14, 8).toISOString(), now), "Hier");
  assert.equal(formatDay(new Date(2026, 2, 3, 8).toISOString(), now), "3 mars");
  assert.equal(formatDay(new Date(2025, 2, 3, 8).toISOString(), now), "3 mars 2025");
  assert.ok(isSameDay(new Date(2026, 5, 15, 1).toISOString(), new Date(2026, 5, 15, 23).toISOString()));
});
