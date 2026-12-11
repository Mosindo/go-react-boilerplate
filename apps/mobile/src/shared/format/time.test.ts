import assert from "node:assert/strict";
import { test } from "node:test";
import { dayLabel, shortDate } from "./time.ts";

test("shortDate shows the time today, 'Hier' yesterday and a date before", () => {
  const now = new Date(2026, 11, 11, 18, 0);
  assert.match(shortDate(new Date(2026, 11, 11, 9, 5).toISOString(), now), /^09:05$/);
  assert.equal(shortDate(new Date(2026, 11, 10, 22, 0).toISOString(), now), "Hier");
  assert.match(shortDate(new Date(2026, 11, 1, 10, 0).toISOString(), now), /1 déc/);
});

test("dayLabel names recent days", () => {
  const now = new Date(2026, 11, 11, 18, 0);
  assert.equal(dayLabel(new Date(2026, 11, 11, 8, 0).toISOString(), now), "Aujourd'hui");
  assert.equal(dayLabel(new Date(2026, 11, 10, 8, 0).toISOString(), now), "Hier");
});
