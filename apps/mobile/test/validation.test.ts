import assert from "node:assert/strict";
import { test } from "node:test";
import { ageFromBirthdate, firstNameProblem, isValidEmail, parseBirthdate, passwordProblem } from "../src/lib/validation.ts";

const now = new Date(2026, 5, 15);

test("email validation", () => {
  assert.ok(isValidEmail(" lea@example.org "));
  assert.ok(!isValidEmail("lea@example"));
  assert.ok(!isValidEmail("lea example.org"));
});

test("password policy mirrors the API", () => {
  assert.equal(passwordProblem("Password1"), null);
  assert.notEqual(passwordProblem("short1"), null);
  assert.notEqual(passwordProblem("onlyletters"), null);
  assert.notEqual(passwordProblem("12345678"), null);
  assert.notEqual(passwordProblem("a1".repeat(37)), null);
});

test("age is computed in full years", () => {
  assert.equal(ageFromBirthdate(new Date(2008, 5, 16), now), 17);
  assert.equal(ageFromBirthdate(new Date(2008, 5, 15), now), 18);
});

test("birthdate parsing enforces adulthood and real dates", () => {
  assert.deepEqual(parseBirthdate("12", "5", "1993", now), { iso: "1993-05-12" });
  assert.ok("error" in parseBirthdate("31", "02", "1993", now));
  assert.ok("error" in parseBirthdate("16", "06", "2008", now));
  assert.ok("error" in parseBirthdate("1", "1", "93", now));
  assert.ok("error" in parseBirthdate("1", "1", "1900", now));
});

test("first name rules", () => {
  assert.equal(firstNameProblem("Marie-Ève"), null);
  assert.equal(firstNameProblem("N'Golo"), null);
  assert.notEqual(firstNameProblem(""), null);
  assert.notEqual(firstNameProblem("<script>"), null);
});
