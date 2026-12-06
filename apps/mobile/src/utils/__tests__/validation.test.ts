import { ageFrom, firstNameError, isValidEmail, parseBirthDate, passwordError } from "../validation";

const now = new Date(2026, 5, 15);

describe("validation", () => {
  it("validates e-mails", () => {
    expect(isValidEmail(" lea@exemple.fr ")).toBe(true);
    expect(isValidEmail("lea@exemple")).toBe(false);
    expect(isValidEmail("lea exemple.fr")).toBe(false);
  });

  it("mirrors the server password policy", () => {
    expect(passwordError("short1")).not.toBeNull();
    expect(passwordError("onlyletters")).not.toBeNull();
    expect(passwordError("12345678")).not.toBeNull();
    expect(passwordError("Password1")).toBeNull();
  });

  it("computes age around birthdays", () => {
    expect(ageFrom(new Date(2008, 5, 16), now)).toBe(17);
    expect(ageFrom(new Date(2008, 5, 15), now)).toBe(18);
  });

  it("parses birth dates and enforces the minimum age", () => {
    expect(parseBirthDate({ day: "2", month: "3", year: "1995" }, now)).toEqual({ iso: "1995-03-02" });
    expect(parseBirthDate({ day: "31", month: "2", year: "1995" }, now).error).toMatch(/existe/);
    expect(parseBirthDate({ day: "1", month: "1", year: "2010" }, now).error).toMatch(/majeures/);
    expect(parseBirthDate({ day: "1", month: "1", year: "95" }, now).error).toBeDefined();
  });

  it("validates first names", () => {
    expect(firstNameError("Léa-Marie")).toBeNull();
    expect(firstNameError("  ")).not.toBeNull();
    expect(firstNameError("L3a")).not.toBeNull();
    expect(firstNameError("<b>")).not.toBeNull();
  });
});
