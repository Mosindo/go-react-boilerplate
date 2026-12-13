import { ageFromBirthdate, firstNameProblem, isValidEmail, parseBirthdate, passwordProblem, splitIsoDate } from "../utils/validation";

const now = new Date(2026, 5, 15); // 15 June 2026

describe("parseBirthdate", () => {
  it("accepts an adult birthdate and returns ISO + age", () => {
    expect(parseBirthdate("14", "3", "1994", now)).toEqual({ ok: true, iso: "1994-03-14", age: 32 });
  });

  it("rejects people under 18, including the day before their birthday", () => {
    expect(parseBirthdate("16", "6", "2008", now).ok).toBe(false);
    expect(parseBirthdate("15", "6", "2008", now).ok).toBe(true);
  });

  it("rejects impossible or incomplete dates", () => {
    expect(parseBirthdate("31", "2", "1990", now).ok).toBe(false);
    expect(parseBirthdate("1", "1", "90", now).ok).toBe(false);
    expect(parseBirthdate("", "", "", now).ok).toBe(false);
    expect(parseBirthdate("1", "1", "1890", now).ok).toBe(false);
  });
});

describe("ageFromBirthdate", () => {
  it("counts full years only", () => {
    expect(ageFromBirthdate(new Date(1990, 5, 16), now)).toBe(35);
    expect(ageFromBirthdate(new Date(1990, 5, 15), now)).toBe(36);
  });
});

describe("credentials", () => {
  it("validates emails", () => {
    expect(isValidEmail(" ana@example.fr ")).toBe(true);
    expect(isValidEmail("ana@example")).toBe(false);
    expect(isValidEmail("ana example.fr")).toBe(false);
  });

  it("mirrors the server password policy", () => {
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("onlyletters")).not.toBeNull();
    expect(passwordProblem("12345678")).not.toBeNull();
    expect(passwordProblem("Password1")).toBeNull();
    expect(passwordProblem("a1".repeat(37))).not.toBeNull();
  });
});

describe("first name", () => {
  it("allows accents, hyphens and apostrophes", () => {
    expect(firstNameProblem("Anne-Sophie")).toBeNull();
    expect(firstNameProblem("Zoë")).toBeNull();
    expect(firstNameProblem("D'Artagnan")).toBeNull();
  });

  it("rejects empty values, digits and markup", () => {
    expect(firstNameProblem("  ")).not.toBeNull();
    expect(firstNameProblem("R2D2")).not.toBeNull();
    expect(firstNameProblem("<b>Ana</b>")).not.toBeNull();
  });
});

it("splits ISO dates for editing", () => {
  expect(splitIsoDate("1994-03-14")).toEqual({ day: "14", month: "03", year: "1994" });
});
