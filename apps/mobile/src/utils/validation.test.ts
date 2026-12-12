import assert from "node:assert/strict";
import { test } from "node:test";
import {
  ageOn,
  parseBirthdate,
  validateAgeRange,
  validateBirthdate,
  validateEmail,
  validateFirstName,
  validatePassword
} from "./validation";

test("parseBirthdate rejects malformed and impossible dates", () => {
  assert.equal(parseBirthdate("1990-02-30"), null);
  assert.equal(parseBirthdate("90-01-01"), null);
  assert.ok(parseBirthdate("1990-02-28"));
});

test("ageOn handles birthdays not yet reached", () => {
  const birth = parseBirthdate("2000-06-15");
  if (!birth) {
    throw new Error("expected a valid date");
  }
  assert.equal(ageOn(birth, new Date(Date.UTC(2026, 5, 14))), 25);
  assert.equal(ageOn(birth, new Date(Date.UTC(2026, 5, 15))), 26);
});

test("validateBirthdate enforces the 18+ rule", () => {
  const today = new Date(Date.UTC(2026, 11, 12));
  assert.equal(validateBirthdate("2008-12-12", today), null);
  assert.match(validateBirthdate("2008-12-13", today) ?? "", /at least 18/);
  assert.match(validateBirthdate("1900-01-01", today) ?? "", /check/);
  assert.match(validateBirthdate("12/12/1990", today) ?? "", /YYYY-MM-DD/);
});

test("credential and profile validators", () => {
  assert.equal(validateEmail("  Someone@Example.com "), null);
  assert.ok(validateEmail("nope"));
  assert.ok(validatePassword("short"));
  assert.equal(validatePassword("long enough"), null);
  assert.ok(validateFirstName("   "));
  assert.equal(validateFirstName("Camille"), null);
  assert.equal(validateFirstName("Anne-Sophie"), null);
  assert.equal(validateFirstName("Zoë O’Neil"), null);
  assert.ok(validateFirstName("R2D2"));
  assert.equal(validateAgeRange(25, 35), null);
  assert.ok(validateAgeRange(17, 30));
  assert.ok(validateAgeRange(40, 30));
});
