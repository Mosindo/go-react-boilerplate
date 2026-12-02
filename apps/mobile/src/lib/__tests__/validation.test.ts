import assert from "node:assert/strict";
import { test } from "node:test";
import { ageOn, birthdateProblem, firstNameProblem, isValidEmail, maskDateInput, parseFrenchDate, passwordProblem } from "../validation.ts";

test("emails are trimmed and validated", () => {
  assert.equal(isValidEmail("  Alice@Example.fr "), true);
  assert.equal(isValidEmail("nope"), false);
  assert.equal(isValidEmail("a@b"), false);
});

test("password rules mirror the API", () => {
  assert.equal(passwordProblem("Motdepasse1"), null);
  assert.notEqual(passwordProblem("court1"), null);
  assert.notEqual(passwordProblem("sanschiffre"), null);
  assert.notEqual(passwordProblem("12345678"), null);
  assert.notEqual(passwordProblem("a1".repeat(40)), null);
});

test("first names", () => {
  assert.equal(firstNameProblem("Jean-Éloïse"), null);
  assert.equal(firstNameProblem("D'Artagnan"), null);
  assert.notEqual(firstNameProblem("  "), null);
  assert.notEqual(firstNameProblem("R2D2"), null);
});

test("date mask and parsing", () => {
  assert.equal(maskDateInput("0103199"), "01/03/199");
  assert.equal(maskDateInput("01/03/1995xx"), "01/03/1995");
  assert.equal(parseFrenchDate("01/03/1995"), "1995-03-01");
  assert.equal(parseFrenchDate("31/02/1995"), null);
  assert.equal(parseFrenchDate("1995-03-01"), null);
});

test("age gate", () => {
  const today = new Date(2026, 5, 15);
  assert.equal(ageOn("2008-06-15", today), 18);
  assert.equal(ageOn("2008-06-16", today), 17);
  assert.equal(birthdateProblem("15/06/2008", today), null);
  assert.match(birthdateProblem("16/06/2008", today) ?? "", /majeures/);
  assert.notEqual(birthdateProblem("99/99/1990", today), null);
});
