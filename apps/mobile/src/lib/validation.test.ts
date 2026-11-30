import assert from "node:assert/strict";
import { test } from "node:test";
import { firstNameError, isValidEmail, parseBirthdate, passwordError, roundCoordinate } from "./validation.ts";

test("email validation", () => {
  assert.equal(isValidEmail(" lea@example.com "), true);
  assert.equal(isValidEmail("lea@example"), false);
  assert.equal(isValidEmail("lea example.com"), false);
});

test("password policy matches the server", () => {
  assert.equal(passwordError("Password123"), null);
  assert.ok(passwordError("short1"));
  assert.ok(passwordError("onlyletters"));
  assert.ok(passwordError("1234567890"));
});

test("first name", () => {
  assert.equal(firstNameError("Jean-Éric"), null);
  assert.ok(firstNameError(""));
  assert.ok(firstNameError("<b>"));
});

test("birthdate parsing enforces adulthood", () => {
  const now = new Date(2026, 5, 15);
  assert.deepEqual(parseBirthdate("15", "6", "2008", now), { value: "2008-06-15" });
  assert.ok(parseBirthdate("16", "6", "2008", now).error);
  assert.ok(parseBirthdate("31", "2", "1990", now).error);
  assert.ok(parseBirthdate("1", "1", "90", now).error);
  assert.ok(parseBirthdate("1", "1", "1900", now).error);
});

test("coordinates are rounded to ~1 km", () => {
  assert.equal(roundCoordinate(48.856613), 48.86);
  assert.equal(roundCoordinate(-2.352222), -2.35);
});
