import {
  ageFromIso,
  isoToFrench,
  maskDate,
  normalizeEmail,
  parseFrenchDate,
  utf8Length,
  validateBirthdate,
  validateEmail,
  validateFirstName,
  validatePassword
} from "../validation";

const now = new Date(2026, 5, 15); // 15 June 2026

describe("validation", () => {
  it("normalizes and validates e-mails", () => {
    expect(normalizeEmail("  Lea@Mail.FR ")).toBe("lea@mail.fr");
    expect(validateEmail("lea@mail.fr")).toBeNull();
    expect(validateEmail("")).not.toBeNull();
    expect(validateEmail("lea@mail")).not.toBeNull();
  });

  it("applies the password policy", () => {
    expect(validatePassword("Password1")).toBeNull();
    expect(validatePassword("short1")).not.toBeNull();
    expect(validatePassword("onlyletters")).not.toBeNull();
    expect(validatePassword("12345678")).not.toBeNull();
    expect(validatePassword("é".repeat(36) + "1")).not.toBeNull(); // 73 bytes
    expect(utf8Length("é")).toBe(2);
  });

  it("validates first names", () => {
    expect(validateFirstName("Léa-Marie")).toBeNull();
    expect(validateFirstName("O’Neil")).toBeNull();
    expect(validateFirstName("")).not.toBeNull();
    expect(validateFirstName("R2D2")).not.toBeNull();
    expect(validateFirstName("<script>")).not.toBeNull();
  });

  it("parses French dates strictly", () => {
    expect(parseFrenchDate("02/04/1995")).toBe("1995-04-02");
    expect(parseFrenchDate("31/02/1995")).toBeNull();
    expect(parseFrenchDate("1995-04-02")).toBeNull();
    expect(isoToFrench("1995-04-02")).toBe("02/04/1995");
    expect(maskDate("02041995")).toBe("02/04/1995");
    expect(maskDate("0204")).toBe("02/04");
  });

  it("enforces the minimum age", () => {
    expect(ageFromIso("2008-06-15", now)).toBe(18);
    expect(ageFromIso("2008-06-16", now)).toBe(17);
    expect(validateBirthdate("15/06/2008", now)).toBeNull();
    expect(validateBirthdate("16/06/2008", now)).not.toBeNull();
    expect(validateBirthdate("01/01/1800", now)).not.toBeNull();
  });
});
