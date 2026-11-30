import assert from "node:assert/strict";
import { test } from "node:test";
import { dayLabel, distanceLabel, relativeTime, shortTime } from "./format.ts";

test("distance labels never reveal precise positions", () => {
  assert.equal(distanceLabel(null), null);
  assert.equal(distanceLabel(1), "À moins de 2 km");
  assert.equal(distanceLabel(15), "À 15 km");
});

test("short time", () => {
  const now = new Date(2026, 5, 15, 18, 0);
  assert.equal(shortTime(new Date(2026, 5, 15, 9, 5).toISOString(), now), "09:05");
  assert.equal(shortTime(new Date(2026, 5, 14, 9, 5).toISOString(), now), "Hier");
  assert.equal(shortTime(new Date(2026, 5, 1, 9, 5).toISOString(), now), "01/06");
});

test("relative time and day labels", () => {
  const now = new Date(2026, 5, 15, 18, 0);
  assert.equal(relativeTime(new Date(2026, 5, 15, 17, 59, 30).toISOString(), now), "À l'instant");
  assert.equal(relativeTime(new Date(2026, 5, 15, 17, 30).toISOString(), now), "Il y a 30 min");
  assert.equal(relativeTime(new Date(2026, 5, 13, 18, 0).toISOString(), now), "Il y a 2 j");
  assert.equal(dayLabel(new Date(2026, 5, 15, 8).toISOString(), now), "Aujourd'hui");
});
