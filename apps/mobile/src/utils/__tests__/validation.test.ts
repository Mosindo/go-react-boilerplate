import { ageAt, parseBirthdate, validateEmail, validateFirstName, validatePassword } from "../validation";

const now = new Date(2026, 5, 15);

describe("validation", () => {
  it("validates emails", () => {
    expect(validateEmail("  Lea@Example.org ")).toBeNull();
    expect(validateEmail("")).not.toBeNull();
    expect(validateEmail("lea@")).not.toBeNull();
  });

  it("enforces the password policy", () => {
    expect(validatePassword("Password123")).toBeNull();
    expect(validatePassword("short1")).not.toBeNull();
    expect(validatePassword("onlyletters")).not.toBeNull();
    expect(validatePassword("12345678")).not.toBeNull();
  });

  it("validates first names", () => {
    expect(validateFirstName("Jean-Éloïse")).toBeNull();
    expect(validateFirstName("R2D2")).not.toBeNull();
    expect(validateFirstName("   ")).not.toBeNull();
  });

  it("computes ages around birthdays", () => {
    expect(ageAt(new Date(2008, 5, 15), now)).toBe(18);
    expect(ageAt(new Date(2008, 5, 16), now)).toBe(17);
  });

  it("parses birthdates and enforces adulthood", () => {
    expect(parseBirthdate({ day: "15", month: "6", year: "2008" }, now)).toEqual({ iso: "2008-06-15" });
    expect(parseBirthdate({ day: "16", month: "6", year: "2008" }, now).error).toMatch(/majeures/);
    expect(parseBirthdate({ day: "31", month: "2", year: "1990" }, now).error).toMatch(/n'existe pas/);
    expect(parseBirthdate({ day: "1", month: "1", year: "90" }, now).error).toMatch(/incomplète/);
  });
});
