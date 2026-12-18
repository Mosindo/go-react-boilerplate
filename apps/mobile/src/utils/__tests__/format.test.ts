import { formatDayLabel, formatDistance, formatListDate } from "../format";

describe("format", () => {
  it("formats approximate distances", () => {
    expect(formatDistance(null)).toBeNull();
    expect(formatDistance(1)).toBe("À moins de 2 km");
    expect(formatDistance(15)).toBe("À 15 km");
  });

  it("formats list dates relative to now", () => {
    const now = new Date(2026, 5, 15, 18, 0);
    expect(formatListDate(new Date(2026, 5, 15, 9, 5).toISOString(), now)).toBe("09:05");
    expect(formatListDate(new Date(2026, 5, 14, 9, 5).toISOString(), now)).toBe("Hier");
    expect(formatListDate(new Date(2026, 4, 2).toISOString(), now)).toBe("02/05");
  });

  it("formats chat day separators", () => {
    const now = new Date(2026, 5, 15, 18, 0);
    expect(formatDayLabel(new Date(2026, 5, 15, 8).toISOString(), now)).toBe("Aujourd'hui");
    expect(formatDayLabel(new Date(2026, 2, 3).toISOString(), now)).toBe("3 mars");
    expect(formatDayLabel(new Date(2025, 2, 3).toISOString(), now)).toBe("3 mars 2025");
  });
});
