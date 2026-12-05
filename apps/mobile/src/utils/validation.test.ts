import { ageFrom, isValidEmail, parseBirthdate, passwordProblem, splitIsoDate } from "./validation";

const NOW = new Date(2026, 11, 5);

describe("parseBirthdate", () => {
  it("accepts an adult birthdate and returns an ISO date", () => {
    expect(parseBirthdate({ day: "4", month: "12", year: "2000" }, NOW)).toEqual({ iso: "2000-12-04" });
  });

  it("rejects minors, including the day before their 18th birthday", () => {
    expect(parseBirthdate({ day: "06", month: "12", year: "2008" }, NOW)).toHaveProperty("error");
    expect(parseBirthdate({ day: "05", month: "12", year: "2008" }, NOW)).toEqual({ iso: "2008-12-05" });
  });

  it("rejects impossible or incomplete dates", () => {
    expect(parseBirthdate({ day: "31", month: "02", year: "1990" }, NOW)).toHaveProperty("error");
    expect(parseBirthdate({ day: "1", month: "1", year: "90" }, NOW)).toHaveProperty("error");
  });

  it("round-trips with splitIsoDate", () => {
    expect(splitIsoDate("1994-07-09")).toEqual({ day: "09", month: "07", year: "1994" });
  });
});

describe("ageFrom", () => {
  it("counts full years only", () => {
    expect(ageFrom(new Date(2000, 11, 6), NOW)).toBe(25);
    expect(ageFrom(new Date(2000, 11, 5), NOW)).toBe(26);
  });
});

describe("credentials", () => {
  it("validates emails", () => {
    expect(isValidEmail("  Zoe@Example.org ")).toBe(true);
    expect(isValidEmail("zoe@")).toBe(false);
  });

  it("mirrors the API password policy", () => {
    expect(passwordProblem("Password1")).toBeNull();
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("lettersonly")).not.toBeNull();
    expect(passwordProblem("x1".repeat(40))).not.toBeNull();
  });
});
