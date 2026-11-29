import { formatDistance, formatHeight, formatListTime, relativeTime } from "../lib/format";

describe("format", () => {
  it("never shows a precise distance", () => {
    expect(formatDistance(1)).toBe("À moins de 1 km");
    expect(formatDistance(12)).toBe("À 12 km");
    expect(formatDistance(null)).toBeNull();
  });

  it("formats list times relative to now", () => {
    const now = new Date(2026, 0, 10, 18, 0);
    expect(formatListTime(new Date(2026, 0, 10, 9, 5).toISOString(), now)).toBe("09:05");
    expect(formatListTime(new Date(2026, 0, 9, 9, 5).toISOString(), now)).toBe("Hier");
  });

  it("formats relative time and height", () => {
    const now = new Date("2026-01-10T18:00:00Z");
    expect(relativeTime("2026-01-10T17:59:30Z", now)).toBe("à l'instant");
    expect(relativeTime("2026-01-10T17:30:00Z", now)).toBe("il y a 30 min");
    expect(formatHeight(178)).toBe("1,78 m");
  });
});
