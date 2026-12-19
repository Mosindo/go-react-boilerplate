import { formatDayLabel, formatDistance, formatListTime, formatRelative } from "../format";

describe("format", () => {
  const now = new Date(2026, 5, 15, 18, 30);

  it("never shows a precise distance under 2 km", () => {
    expect(formatDistance(1)).toBe("À moins de 2 km");
    expect(formatDistance(2)).toBe("À moins de 2 km");
    expect(formatDistance(12)).toBe("À 12 km");
    expect(formatDistance(null)).toBeNull();
  });

  it("formats list times", () => {
    expect(formatListTime(new Date(2026, 5, 15, 9, 5).toISOString(), now)).toBe("09:05");
    expect(formatListTime(new Date(2026, 5, 14, 9, 5).toISOString(), now)).toBe("Hier");
    expect(formatListTime(new Date(2026, 4, 1).toISOString(), now)).toBe("01/05");
  });

  it("formats day labels and relative times", () => {
    expect(formatDayLabel(new Date(2026, 5, 15, 8).toISOString(), now)).toBe("Aujourd'hui");
    expect(formatDayLabel(new Date(2025, 0, 3).toISOString(), now)).toBe("3 janv. 2025");
    expect(formatRelative(new Date(2026, 5, 15, 18, 25).toISOString(), now)).toBe("Il y a 5 min");
  });
});
