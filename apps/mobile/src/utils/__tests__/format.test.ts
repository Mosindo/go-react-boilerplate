import { formatDistance, formatRelative, sameDay } from "../format";

describe("format", () => {
  it("never shows a precise distance under 1 km", () => {
    expect(formatDistance(1)).toBe("À moins de 1 km");
    expect(formatDistance(12)).toBe("À 12 km");
    expect(formatDistance(null)).toBeNull();
  });

  it("formats relative times", () => {
    const now = new Date(2026, 5, 15, 14, 0, 0);
    expect(formatRelative(new Date(2026, 5, 15, 13, 59, 30).toISOString(), now)).toBe("À l'instant");
    expect(formatRelative(new Date(2026, 5, 15, 13, 50).toISOString(), now)).toBe("10 min");
    expect(formatRelative(new Date(2026, 5, 15, 8, 5).toISOString(), now)).toBe("08:05");
    expect(formatRelative(new Date(2026, 5, 14, 22, 0).toISOString(), now)).toBe("Hier");
    expect(formatRelative(new Date(2026, 2, 3, 9, 0).toISOString(), now)).toBe("03/03");
  });

  it("compares days", () => {
    expect(sameDay(new Date(2026, 1, 1, 1).toISOString(), new Date(2026, 1, 1, 23).toISOString())).toBe(true);
  });
});
