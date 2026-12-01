import { formatDistance, formatRelative, formatDay, isSameDay } from "../format";
import { checkBirthdate, isValidEmail, isValidFirstName, passwordProblem, ageOn } from "../validation";
import { genderLabel, goalLabel } from "../labels";

describe("validation", () => {
  const now = new Date(2026, 0, 1);

  it("enforces the 18+ rule on the exact birthday boundary", () => {
    expect(checkBirthdate("1", "1", "2008", now)).toEqual({ ok: true, iso: "2008-01-01", age: 18 });
    const tooYoung = checkBirthdate("2", "1", "2008", now);
    expect(tooYoung.ok).toBe(false);
  });

  it("rejects impossible dates", () => {
    expect(checkBirthdate("30", "2", "1995", now).ok).toBe(false);
    expect(checkBirthdate("1", "1", "95", now).ok).toBe(false);
    expect(checkBirthdate("", "1", "1995", now).ok).toBe(false);
  });

  it("computes age", () => {
    expect(ageOn(new Date(2000, 5, 15), new Date(2026, 5, 14))).toBe(25);
    expect(ageOn(new Date(2000, 5, 15), new Date(2026, 5, 15))).toBe(26);
  });

  it("mirrors the server password policy", () => {
    expect(passwordProblem("short1")).not.toBeNull();
    expect(passwordProblem("onlyletters")).not.toBeNull();
    expect(passwordProblem("12345678")).not.toBeNull();
    expect(passwordProblem("Password123")).toBeNull();
  });

  it("validates e-mails and first names", () => {
    expect(isValidEmail("  Someone@Example.com ")).toBe(true);
    expect(isValidEmail("nope@")).toBe(false);
    expect(isValidFirstName("Anne-Sophie")).toBe(true);
    expect(isValidFirstName("Zoë")).toBe(true);
    expect(isValidFirstName("<b>")).toBe(false);
    expect(isValidFirstName("   ")).toBe(false);
  });
});

describe("format", () => {
  it("formats approximate distances without false precision", () => {
    expect(formatDistance(undefined)).toBeNull();
    expect(formatDistance(1)).toBe("À moins de 2 km");
    expect(formatDistance(15)).toBe("À environ 15 km");
  });

  it("formats relative times", () => {
    const now = new Date(2026, 4, 10, 12, 0, 0);
    expect(formatRelative(new Date(2026, 4, 10, 11, 59, 30).toISOString(), now)).toBe("à l'instant");
    expect(formatRelative(new Date(2026, 4, 10, 11, 45).toISOString(), now)).toBe("15 min");
    expect(formatRelative(new Date(2026, 4, 10, 9, 0).toISOString(), now)).toBe("3 h");
    expect(formatRelative(new Date(2026, 4, 9, 9, 0).toISOString(), now)).toBe("hier");
    expect(formatRelative(new Date(2026, 2, 1, 9, 0).toISOString(), now)).toBe("01/03");
  });

  it("labels days in conversations", () => {
    const now = new Date(2026, 4, 10, 12, 0, 0);
    expect(formatDay(new Date(2026, 4, 10, 8).toISOString(), now)).toBe("Aujourd'hui");
    expect(formatDay(new Date(2026, 4, 9, 8).toISOString(), now)).toBe("Hier");
    expect(isSameDay(new Date(2026, 4, 9, 1).toISOString(), new Date(2026, 4, 9, 23).toISOString())).toBe(true);
  });
});

describe("labels", () => {
  it("translates enums", () => {
    expect(genderLabel("nonbinary")).toBe("Non-binaire");
    expect(goalLabel("long_term")).toBe("Une relation sérieuse");
  });
});
