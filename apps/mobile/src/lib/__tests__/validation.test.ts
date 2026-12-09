import { test } from "node:test";
import assert from "node:assert/strict";
import {
  ageOn,
  normalizeEmail,
  normalizeResetCode,
  toIsoDate,
  validateBirthdate,
  validateEmail,
  validateFirstName,
  validatePassword
} from "../validation.ts";

test("email normalisation and validation", () => {
  assert.equal(normalizeEmail("  Alice@Example.COM "), "alice@example.com");
  assert.equal(validateEmail("alice@example.com"), null);
  assert.notEqual(validateEmail(""), null);
  assert.notEqual(validateEmail("alice@"), null);
  assert.notEqual(validateEmail("Alice <alice@example.com>"), null);
});

test("password policy matches the API", () => {
  assert.equal(validatePassword("abcdefg1"), null);
  assert.notEqual(validatePassword("short1"), null);
  assert.notEqual(validatePassword("onlyletters"), null);
  assert.notEqual(validatePassword("12345678"), null);
  assert.notEqual(validatePassword("a1".repeat(37)), null);
});

test("first name accepts accents and compound names only", () => {
  assert.equal(validateFirstName("Anne-Laure"), null);
  assert.equal(validateFirstName("Zoé"), null);
  assert.equal(validateFirstName("D'Artagnan"), null);
  assert.notEqual(validateFirstName("R2D2"), null);
  assert.notEqual(validateFirstName(" "), null);
  assert.notEqual(validateFirstName("<b>"), null);
});

test("dates are parsed strictly", () => {
  assert.equal(toIsoDate("5", "3", "1994"), "1994-03-05");
  assert.equal(toIsoDate("31", "2", "1994"), null);
  assert.equal(toIsoDate("10", "10", "94"), null);
  assert.equal(toIsoDate("aa", "1", "1990"), null);
});

test("age gate rejects minors on the day before their 18th birthday", () => {
  const now = new Date(Date.UTC(2026, 5, 15));
  assert.equal(ageOn("2008-06-15", now), 18);
  assert.equal(ageOn("2008-06-16", now), 17);
  assert.equal(validateBirthdate("2008-06-15", now), null);
  assert.notEqual(validateBirthdate("2008-06-16", now), null);
  assert.notEqual(validateBirthdate(null, now), null);
});

test("reset codes are normalised like the API", () => {
  assert.equal(normalizeResetCode(" abcde-fghjk "), "ABCDEFGHJK");
  assert.equal(normalizeResetCode("o0i1"), "");
});
