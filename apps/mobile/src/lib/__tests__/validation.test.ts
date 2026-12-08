import { ageOn, isValidEmail, parseBirthdate, passwordProblem, splitIsoDate } from "../validation";

const now = new Date(2026, 5, 15);

describe("ageOn", () => {
  it("counts full years only", () => {
    expect(ageOn(new Date(2008, 5, 16), now)).toBe(17);
    expect(ageOn(new Date(2008, 5, 15), now)).toBe(18);
  });
});

describe("parseBirthdate", () => {
  it("returns an ISO date for adults", () => {
    expect(parseBirthdate("3", "7", "1994", now)).toEqual({ ok: true, iso: "1994-07-03" });
  });
  it("rejects minors", () => {
    const result = parseBirthdate("16", "06", "2008", now);
    expect(result.ok).toBe(false);
  });
  it("rejects impossible dates and bad formats", () => {
    expect(parseBirthdate("31", "02", "1990", now).ok).toBe(false);
    expect(parseBirthdate("1", "1", "90", now).ok).toBe(false);
    expect(parseBirthdate("1", "1", "1900", now).ok).toBe(false);
  });
});

describe("splitIsoDate", () => {
  it("splits and tolerates null", () => {
    expect(splitIsoDate("1994-07-03")).toEqual({ day: "03", month: "07", year: "1994" });
    expect(splitIsoDate(null)).toEqual({ day: "", month: "", year: "" });
  });
});

describe("credentials", () => {
  it("validates e-mails", () => {
    expect(isValidEmail(" a@b.co ")).toBe(true);
    expect(isValidEmail("nope")).toBe(false);
  });
  it("mirrors the API password policy", () => {
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("onlyletters")).not.toBeNull();
    expect(passwordProblem("12345678")).not.toBeNull();
    expect(passwordProblem("letters123")).toBeNull();
  });
});
