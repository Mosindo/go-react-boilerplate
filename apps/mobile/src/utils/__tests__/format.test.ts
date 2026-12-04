import { distanceLabel, relativeTime, shortTimestamp } from "../format";

describe("format", () => {
  it("never shows a precise distance", () => {
    expect(distanceLabel(null)).toBeNull();
    expect(distanceLabel(2)).toBe("À moins de 2 km");
    expect(distanceLabel(15)).toBe("À 15 km");
  });

  it("formats short timestamps", () => {
    const now = new Date(2026, 5, 10, 18, 0);
    expect(shortTimestamp(new Date(2026, 5, 10, 9, 5).toISOString(), now)).toBe("09:05");
    expect(shortTimestamp(new Date(2026, 5, 9, 9, 5).toISOString(), now)).toBe("Hier");
    expect(shortTimestamp(new Date(2026, 4, 1, 9, 5).toISOString(), now)).toBe("01/05");
  });

  it("formats relative times", () => {
    const now = new Date(2026, 5, 10, 18, 0);
    expect(relativeTime(new Date(2026, 5, 10, 17, 59, 30).toISOString(), now)).toBe("à l'instant");
    expect(relativeTime(new Date(2026, 5, 10, 17, 30).toISOString(), now)).toBe("il y a 30 min");
    expect(relativeTime(new Date(2026, 5, 10, 15, 0).toISOString(), now)).toBe("il y a 3 h");
  });
});
