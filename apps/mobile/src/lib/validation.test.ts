import assert from "node:assert/strict";
import { test } from "node:test";
import { firstNameProblem, isValidEmail, parseBirthdate, passwordProblem } from "./validation.ts";

const today = new Date(2026, 5, 15);

test("parseBirthdate enforces 18+", () => {
  const ok = parseBirthdate("15", "06", "2008", today);
  assert.equal(ok.ok, true);
  if (ok.ok) {
    assert.equal(ok.iso, "2008-06-15");
    assert.equal(ok.age, 18);
  }
  const minor = parseBirthdate("16", "06", "2008", today);
  assert.equal(minor.ok, false);
  assert.equal(parseBirthdate("31", "02", "1990", today).ok, false);
  assert.equal(parseBirthdate("01", "01", "90", today).ok, false);
  assert.equal(parseBirthdate("aa", "01", "1990", today).ok, false);
});

test("passwordProblem", () => {
  assert.equal(passwordProblem("Password1"), null);
  assert.notEqual(passwordProblem("short1"), null);
  assert.notEqual(passwordProblem("onlyletters"), null);
  assert.notEqual(passwordProblem("a1".repeat(40)), null);
});

test("isValidEmail", () => {
  assert.equal(isValidEmail(" a@b.fr "), true);
  assert.equal(isValidEmail("a@b"), false);
  assert.equal(isValidEmail("nope"), false);
});

test("firstNameProblem", () => {
  assert.equal(firstNameProblem("Jean-Luc"), null);
  assert.equal(firstNameProblem("Chloé"), null);
  assert.notEqual(firstNameProblem(""), null);
  assert.notEqual(firstNameProblem("R2D2"), null);
});
