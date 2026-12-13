import { formatDayLabel, formatDistance, formatListTime, formatRelative, sameDay } from "../utils/format";

const now = new Date(2026, 5, 15, 18, 30); // Monday 15 June 2026, 18:30

describe("formatDistance", () => {
  it("never reveals precise distances", () => {
    expect(formatDistance(1)).toBe("À moins de 2 km");
    expect(formatDistance(15)).toBe("À 15 km");
    expect(formatDistance(null)).toBeNull();
    expect(formatDistance(undefined)).toBeNull();
  });
});

describe("formatListTime", () => {
  it("shows the clock today, then relative day names, then the date", () => {
    expect(formatListTime(new Date(2026, 5, 15, 9, 5).toISOString(), now)).toBe("09:05");
    expect(formatListTime(new Date(2026, 5, 14, 23, 0).toISOString(), now)).toBe("Hier");
    expect(formatListTime(new Date(2026, 5, 11, 12, 0).toISOString(), now)).toBe("jeu.");
    expect(formatListTime(new Date(2026, 4, 2, 12, 0).toISOString(), now)).toBe("02/05/2026");
  });
});

describe("formatDayLabel", () => {
  it("labels chat day separators", () => {
    expect(formatDayLabel(new Date(2026, 5, 15, 1).toISOString(), now)).toBe("Aujourd'hui");
    expect(formatDayLabel(new Date(2026, 5, 14, 1).toISOString(), now)).toBe("Hier");
    expect(formatDayLabel(new Date(2026, 2, 3, 1).toISOString(), now)).toBe("3 mars 2026");
  });
});

describe("formatRelative", () => {
  it("uses coarse relative units", () => {
    expect(formatRelative(new Date(now.getTime() - 20_000).toISOString(), now)).toBe("à l'instant");
    expect(formatRelative(new Date(now.getTime() - 5 * 60_000).toISOString(), now)).toBe("il y a 5 min");
    expect(formatRelative(new Date(now.getTime() - 3 * 3_600_000).toISOString(), now)).toBe("il y a 3 h");
    expect(formatRelative(new Date(now.getTime() - 2 * 86_400_000).toISOString(), now)).toBe("il y a 2 j");
  });
});

it("compares calendar days", () => {
  expect(sameDay(new Date(2026, 5, 15, 0, 1).toISOString(), new Date(2026, 5, 15, 23, 59).toISOString())).toBe(true);
  expect(sameDay(new Date(2026, 5, 15).toISOString(), new Date(2026, 5, 16).toISOString())).toBe(false);
});
