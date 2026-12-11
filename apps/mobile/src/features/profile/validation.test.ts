import assert from "node:assert/strict";
import { test } from "node:test";
import { ageFromBirthdate, toIsoDate, validateProfile } from "./validation.ts";

const base = {
  firstName: "Zoé",
  birthdate: "1995-03-14",
  gender: "woman" as const,
  bio: "",
  jobTitle: "",
  heightCm: null,
  city: "",
  interestIds: []
};

test("ageFromBirthdate computes full years and rejects impossible dates", () => {
  const now = new Date(Date.UTC(2026, 11, 11));
  assert.equal(ageFromBirthdate("2008-12-11", now), 18);
  assert.equal(ageFromBirthdate("2008-12-12", now), 17);
  assert.equal(ageFromBirthdate("2001-02-30", now), null);
  assert.equal(ageFromBirthdate("not-a-date", now), null);
});

test("toIsoDate pads day and month", () => {
  assert.equal(toIsoDate("4", "7", "1990"), "1990-07-04");
});

test("validateProfile enforces the product rules", () => {
  assert.equal(validateProfile(base), null);
  assert.match(validateProfile({ ...base, firstName: "" }) ?? "", /prénom/);
  assert.match(validateProfile({ ...base, firstName: "R2D2" }) ?? "", /lettres/);
  const minor = new Date();
  minor.setFullYear(minor.getFullYear() - 17);
  assert.match(validateProfile({ ...base, birthdate: minor.toISOString().slice(0, 10) }) ?? "", /majeures/);
  assert.match(validateProfile({ ...base, heightCm: 300 }) ?? "", /taille/);
  assert.match(validateProfile({ ...base, interestIds: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11] }) ?? "", /10/);
});
