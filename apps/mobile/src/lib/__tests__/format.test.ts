import assert from "node:assert/strict";
import { test } from "node:test";
import { dayLabel, formatDistance, genderLabel, relativeTime } from "../format.ts";

test("distance is approximate", () => {
  assert.equal(formatDistance(null), null);
  assert.equal(formatDistance(5), "À moins de 5 km");
  assert.equal(formatDistance(15), "À environ 15 km");
});

test("relative time", () => {
  const now = new Date(2026, 2, 10, 15, 0, 0);
  assert.equal(relativeTime(new Date(2026, 2, 10, 14, 59, 40).toISOString(), now), "à l'instant");
  assert.equal(relativeTime(new Date(2026, 2, 10, 14, 30).toISOString(), now), "30 min");
  assert.equal(relativeTime(new Date(2026, 2, 10, 9, 5).toISOString(), now), "09:05");
  assert.equal(relativeTime(new Date(2026, 2, 9, 9, 5).toISOString(), now), "hier");
  assert.equal(relativeTime(new Date(2026, 1, 1, 9, 5).toISOString(), now), "01/02");
});

test("day labels and genders", () => {
  const now = new Date(2026, 2, 10, 15, 0, 0);
  assert.equal(dayLabel(new Date(2026, 2, 10, 8).toISOString(), now), "Aujourd'hui");
  assert.equal(dayLabel(new Date(2026, 2, 9, 8).toISOString(), now), "Hier");
  assert.equal(dayLabel(new Date(2026, 2, 3, 8).toISOString(), now), "3 mars 2026");
  assert.equal(genderLabel("nonbinary"), "Non-binaire");
});
