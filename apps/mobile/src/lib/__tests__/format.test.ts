import { formatDay, formatDistance, formatListTime, relativeTime } from "../format";

const now = new Date(2026, 5, 15, 18, 30);

describe("format", () => {
  it("formats approximate distances", () => {
    expect(formatDistance(null)).toBeNull();
    expect(formatDistance(1)).toBe("À moins de 1 km");
    expect(formatDistance(15)).toBe("À 15 km");
  });

  it("formats list times relative to now", () => {
    expect(formatListTime(new Date(2026, 5, 15, 9, 5).toISOString(), now)).toBe("09:05");
    expect(formatListTime(new Date(2026, 5, 14, 9, 5).toISOString(), now)).toBe("Hier");
    expect(formatListTime(new Date(2026, 5, 12, 9, 5).toISOString(), now)).toBe("ven.");
    expect(formatListTime(new Date(2026, 4, 2, 9, 5).toISOString(), now)).toBe("02/05");
  });

  it("formats chat day separators and relative times", () => {
    expect(formatDay(new Date(2026, 5, 15).toISOString(), now)).toBe("Aujourd'hui");
    expect(formatDay(new Date(2026, 2, 3).toISOString(), now)).toBe("3 mars");
    expect(formatDay(new Date(2025, 2, 3).toISOString(), now)).toBe("3 mars 2025");
    expect(relativeTime(new Date(now.getTime() - 30_000).toISOString(), now)).toBe("À l'instant");
    expect(relativeTime(new Date(now.getTime() - 5 * 60_000).toISOString(), now)).toBe("Il y a 5 min");
  });
});
