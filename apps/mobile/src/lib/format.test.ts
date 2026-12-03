import assert from "node:assert/strict";
import { test } from "node:test";
import { dayLabel, distanceLabel, genderLabel, initials, shortRelative } from "./format.ts";
import { messageForCode } from "./errors.ts";

test("distanceLabel never shows an exact position", () => {
  assert.equal(distanceLabel(null), null);
  assert.equal(distanceLabel(2), "À moins de 2 km");
  assert.equal(distanceLabel(15), "À environ 15 km");
});

test("shortRelative", () => {
  const now = new Date(2026, 5, 15, 18, 0, 0);
  assert.equal(shortRelative(new Date(2026, 5, 15, 17, 59, 30).toISOString(), now), "à l'instant");
  assert.equal(shortRelative(new Date(2026, 5, 15, 17, 30, 0).toISOString(), now), "30 min");
  assert.equal(shortRelative(new Date(2026, 5, 15, 9, 5, 0).toISOString(), now), "09:05");
  assert.equal(shortRelative(new Date(2026, 5, 14, 9, 5, 0).toISOString(), now), "hier");
  assert.equal(shortRelative(new Date(2026, 2, 3, 9, 5, 0).toISOString(), now), "03/03");
});

test("dayLabel", () => {
  const now = new Date(2026, 5, 15, 18, 0, 0);
  assert.equal(dayLabel(new Date(2026, 5, 15, 1).toISOString(), now), "Aujourd'hui");
  assert.equal(dayLabel(new Date(2026, 5, 14, 23).toISOString(), now), "Hier");
  assert.equal(dayLabel(new Date(2025, 11, 1, 12).toISOString(), now), "01/12/2025");
});

test("labels", () => {
  assert.equal(genderLabel("nonbinary"), "Non-binaire");
  assert.equal(initials(" léa"), "L");
  assert.equal(messageForCode("too_young"), "Lueur est réservée aux personnes majeures.");
  assert.equal(messageForCode("unknown", "fallback"), "fallback");
});
