// Run with: npm test (Node's built-in test runner with type stripping).
import { test } from "node:test";
import assert from "node:assert/strict";
import { ageOn, clampAgeRange, firstNameProblem, isValidEmail, parseBirthdate, passwordProblem } from "./validation.ts";
import { conversationTime, distanceLabel, isReadBy, relativeTime } from "./format.ts";

const now = new Date(Date.UTC(2026, 5, 15, 12));

test("email validation", () => {
  assert.equal(isValidEmail("  Alice@Example.com "), true);
  assert.equal(isValidEmail("alice@localhost"), false);
  assert.equal(isValidEmail("not an email"), false);
});

test("password policy mirrors the API", () => {
  assert.equal(passwordProblem("Password1"), null);
  assert.notEqual(passwordProblem("short1"), null);
  assert.notEqual(passwordProblem("onlyletters"), null);
  assert.notEqual(passwordProblem("12345678"), null);
});

test("age computation handles birthdays", () => {
  assert.equal(ageOn(new Date(Date.UTC(2008, 5, 15)), now), 18);
  assert.equal(ageOn(new Date(Date.UTC(2008, 5, 16)), now), 17);
});

test("birthdate parsing enforces 18+ and real dates", () => {
  const ok = parseBirthdate("15", "6", "2008", now);
  assert.deepEqual(ok, { ok: true, iso: "2008-06-15", age: 18 });
  assert.equal(parseBirthdate("16", "6", "2008", now).ok, false);
  assert.equal(parseBirthdate("31", "2", "1990", now).ok, false);
  assert.equal(parseBirthdate("1", "1", "90", now).ok, false);
  assert.equal(parseBirthdate("1", "1", "2030", now).ok, false);
});

test("first name rules", () => {
  assert.equal(firstNameProblem("Jean-Luc"), null);
  assert.equal(firstNameProblem("Zoé"), null);
  assert.notEqual(firstNameProblem(""), null);
  assert.notEqual(firstNameProblem("<b>"), null);
  assert.notEqual(firstNameProblem("Bob1"), null);
});

test("age range clamping", () => {
  assert.deepEqual(clampAgeRange(10, 200), [18, 99]);
  assert.deepEqual(clampAgeRange(40, 30), [40, 40]);
});

test("distance labels never show precise values", () => {
  assert.equal(distanceLabel(null), null);
  assert.equal(distanceLabel(2), "À moins de 2 km");
  assert.equal(distanceLabel(15), "À environ 15 km");
});

test("conversation time formatting", () => {
  const local = new Date(2026, 5, 15, 18, 30);
  assert.equal(conversationTime(new Date(2026, 5, 15, 9, 5).toISOString(), local), "09:05");
  assert.equal(conversationTime(new Date(2026, 5, 14, 22, 0).toISOString(), local), "Hier");
  assert.equal(conversationTime(new Date(2026, 4, 2, 10, 0).toISOString(), local), "02/05");
});

test("relative time", () => {
  assert.equal(relativeTime(new Date(now.getTime() - 30_000).toISOString(), now), "à l'instant");
  assert.equal(relativeTime(new Date(now.getTime() - 5 * 60_000).toISOString(), now), "il y a 5 min");
  assert.equal(relativeTime(new Date(now.getTime() - 3 * 3_600_000).toISOString(), now), "il y a 3 h");
});

test("read receipts", () => {
  assert.equal(isReadBy("2026-06-15T10:00:00Z", "2026-06-15T10:00:01Z"), true);
  assert.equal(isReadBy("2026-06-15T10:00:02Z", "2026-06-15T10:00:01Z"), false);
  assert.equal(isReadBy("2026-06-15T10:00:02Z", null), false);
});
