import { test } from "node:test";
import assert from "node:assert/strict";
import { formatDistance, formatMessageTime, formatRelative, truncate } from "../src/utils/format.ts";
import { isValidEmail, isValidFirstName, isoToFrench, maskBirthdate, parseBirthdate, passwordProblem } from "../src/utils/validation.ts";
import { decideSwipe, mergeDeck, rotationFor, stampOpacity } from "../src/utils/swipe.ts";
import { clientId } from "../src/utils/id.ts";

const now = new Date(2026, 5, 15, 12, 0, 0);

test("birthdate parsing enforces adulthood and real dates", () => {
  assert.deepEqual(parseBirthdate("15/06/2008", now), { ok: true, iso: "2008-06-15", age: 18 });
  assert.equal(parseBirthdate("16/06/2008", now).ok, false);
  assert.equal(parseBirthdate("31/02/1990", now).ok, false);
  assert.equal(parseBirthdate("1990-02-03", now).ok, false);
  assert.equal(parseBirthdate("01/01/1900", now).ok, false);
  assert.equal(isoToFrench("1990-02-03"), "03/02/1990");
  assert.equal(maskBirthdate("03021990"), "03/02/1990");
  assert.equal(maskBirthdate("0302"), "03/02");
});

test("credential validation", () => {
  assert.ok(isValidEmail("  Alice@Example.com "));
  assert.ok(!isValidEmail("alice@localhost"));
  assert.equal(passwordProblem("Password123"), null);
  assert.notEqual(passwordProblem("short1"), null);
  assert.notEqual(passwordProblem("lettersonly"), null);
  assert.ok(isValidFirstName("Zoé"));
  assert.ok(isValidFirstName("Jean-Luc"));
  assert.ok(!isValidFirstName("R2D2"));
});

test("swipe decisions", () => {
  assert.equal(decideSwipe(200, 0, 400), "like");
  assert.equal(decideSwipe(-200, 0, 400), "pass");
  assert.equal(decideSwipe(40, 0, 400), null);
  assert.equal(decideSwipe(40, 1.5, 400), "like");
  assert.equal(decideSwipe(-40, -1.5, 400), "pass");
  assert.equal(decideSwipe(10, 2, 400), null);
  assert.equal(rotationFor(10_000, 400), 12);
  assert.equal(stampOpacity(-50, 400, "like"), 0);
  assert.equal(stampOpacity(500, 400, "like"), 1);
});

test("deck merging skips duplicates and already seen profiles", () => {
  const deck = [{ userId: "a" }, { userId: "b" }];
  const merged = mergeDeck(deck, [{ userId: "b" }, { userId: "c" }, { userId: "d" }], new Set(["d"]));
  assert.deepEqual(
    merged.map((c) => c.userId),
    ["a", "b", "c"]
  );
});

test("formatting", () => {
  assert.equal(formatDistance(null), null);
  assert.equal(formatDistance(1), "À moins d'1 km");
  assert.equal(formatDistance(15), "À 15 km");
  assert.equal(formatRelative(new Date(2026, 5, 15, 11, 59, 30).toISOString(), now), "à l'instant");
  assert.equal(formatRelative(new Date(2026, 5, 15, 11, 30).toISOString(), now), "il y a 30 min");
  assert.equal(formatRelative(new Date(2026, 5, 14, 20, 0).toISOString(), now), "hier");
  assert.equal(formatMessageTime(new Date(2026, 5, 15, 9, 5).toISOString(), now), "09:05");
  assert.equal(truncate("abcdef", 4), "abc…");
});

test("client ids look like UUID v4", () => {
  assert.match(clientId(), /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
});
