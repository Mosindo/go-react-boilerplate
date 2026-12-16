import { ageFromBirthdate, checkBirthdate, isValidEmail, isValidFirstName, passwordProblem } from "../validation";

describe("validation", () => {
  const now = new Date(2026, 11, 16);

  it("computes ages around birthdays", () => {
    expect(ageFromBirthdate(new Date(2000, 11, 17), now)).toBe(25);
    expect(ageFromBirthdate(new Date(2000, 11, 16), now)).toBe(26);
  });

  it("enforces the 18+ rule and real dates", () => {
    expect(checkBirthdate("17", "12", "2008", now)).toEqual({ ok: false, error: expect.stringContaining("majeures") });
    expect(checkBirthdate("16", "12", "2008", now)).toEqual({ ok: true, iso: "2008-12-16", age: 18 });
    expect(checkBirthdate("31", "02", "1990", now).ok).toBe(false);
    expect(checkBirthdate("1", "1", "90", now).ok).toBe(false);
  });

  it("mirrors the server password policy", () => {
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("onlyletters")).not.toBeNull();
    expect(passwordProblem("12345678")).not.toBeNull();
    expect(passwordProblem("Motdepasse1")).toBeNull();
  });

  it("validates emails and first names", () => {
    expect(isValidEmail(" alice@example.com ")).toBe(true);
    expect(isValidEmail("alice@localhost")).toBe(false);
    expect(isValidFirstName("Zoé")).toBe(true);
    expect(isValidFirstName("Jean-Luc")).toBe(true);
    expect(isValidFirstName("R2D2")).toBe(false);
    expect(isValidFirstName("   ")).toBe(false);
  });
});
