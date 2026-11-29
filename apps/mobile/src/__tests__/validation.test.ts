import { parseBirthdate, validateEmail, validateFirstName, validatePassword } from "../lib/validation";

const now = new Date(2026, 5, 15);

describe("validation", () => {
  it("validates emails", () => {
    expect(validateEmail("  Alice@Example.com ")).toBeNull();
    expect(validateEmail("")).not.toBeNull();
    expect(validateEmail("not-an-email")).not.toBeNull();
  });

  it("mirrors the server password policy", () => {
    expect(validatePassword("Password123")).toBeNull();
    expect(validatePassword("short1")).not.toBeNull();
    expect(validatePassword("onlyletters")).not.toBeNull();
    expect(validatePassword("12345678")).not.toBeNull();
  });

  it("accepts accented first names and rejects symbols", () => {
    expect(validateFirstName("Chloé")).toBeNull();
    expect(validateFirstName("Jean-Luc")).toBeNull();
    expect(validateFirstName("R2D2")).not.toBeNull();
    expect(validateFirstName("<b>")).not.toBeNull();
  });

  it("enforces adults only and real dates", () => {
    expect(parseBirthdate({ day: "15", month: "06", year: "2008" }, now)).toEqual({ iso: "2008-06-15", age: 18 });
    expect(parseBirthdate({ day: "16", month: "06", year: "2008" }, now)).toHaveProperty("error");
    expect(parseBirthdate({ day: "30", month: "02", year: "1990" }, now)).toHaveProperty("error");
    expect(parseBirthdate({ day: "1", month: "1", year: "90" }, now)).toHaveProperty("error");
  });
});
