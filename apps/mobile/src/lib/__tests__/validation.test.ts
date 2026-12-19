import { firstNameProblem, isValidEmail, parseBirthdate, passwordProblem } from "../validation";

describe("validation", () => {
  const now = new Date(2026, 5, 15);

  it("accepts adults and rejects minors", () => {
    expect(parseBirthdate("15", "06", "2008", now)).toEqual({ ok: true, iso: "2008-06-15", age: 18 });
    const minor = parseBirthdate("16", "06", "2008", now);
    expect(minor.ok).toBe(false);
  });

  it("rejects impossible dates", () => {
    expect(parseBirthdate("31", "02", "1990", now).ok).toBe(false);
    expect(parseBirthdate("1", "1", "90", now).ok).toBe(false);
    expect(parseBirthdate("1", "1", "1900", now).ok).toBe(false);
  });

  it("validates emails", () => {
    expect(isValidEmail("  Léa@Example.com ")).toBe(true);
    expect(isValidEmail("nope")).toBe(false);
    expect(isValidEmail("a@b")).toBe(false);
  });

  it("mirrors the server password policy", () => {
    expect(passwordProblem("Password1")).toBeNull();
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("onlyletters")).not.toBeNull();
    expect(passwordProblem("12345678")).not.toBeNull();
  });

  it("validates first names", () => {
    expect(firstNameProblem("Jean-Marc")).toBeNull();
    expect(firstNameProblem("Zoë")).toBeNull();
    expect(firstNameProblem("R2D2")).not.toBeNull();
    expect(firstNameProblem("  ")).not.toBeNull();
  });
});
