import { firstNameProblem, isValidEmail, normalizeEmail, parseBirthdate, passwordProblem } from "../validation";

describe("validation", () => {
  it("normalizes and validates e-mails", () => {
    expect(normalizeEmail("  Alice@Example.COM ")).toBe("alice@example.com");
    expect(isValidEmail("a@b.co")).toBe(true);
    expect(isValidEmail("nope")).toBe(false);
    expect(isValidEmail("a@b")).toBe(false);
  });

  it("mirrors the server password policy", () => {
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("onlyletters")).not.toBeNull();
    expect(passwordProblem("12345678")).not.toBeNull();
    expect(passwordProblem("Password1")).toBeNull();
  });

  it("validates first names", () => {
    expect(firstNameProblem("Marie-Anne")).toBeNull();
    expect(firstNameProblem("D'Artagnan")).toBeNull();
    expect(firstNameProblem("")).not.toBeNull();
    expect(firstNameProblem("R2D2")).not.toBeNull();
  });

  it("parses birthdates and enforces 18+", () => {
    const today = new Date(2026, 0, 1);
    expect(parseBirthdate("01", "01", "2008", today)).toEqual({ iso: "2008-01-01", age: 18 });
    expect(parseBirthdate("02", "01", "2008", today)).toEqual({ error: "Lueur est réservé aux personnes majeures." });
    expect(parseBirthdate("31", "02", "1990", today)).toEqual({ error: "Cette date n'existe pas." });
    expect(parseBirthdate("1", "1", "90", today)).toEqual({ error: "Date incomplète." });
  });
});
