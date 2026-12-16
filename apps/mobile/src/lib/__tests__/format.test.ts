import { distanceLabel, relativeLabel } from "../format";

describe("format", () => {
  it("shows only approximate distances", () => {
    expect(distanceLabel(null)).toBeNull();
    expect(distanceLabel(1)).toBe("À moins de 1 km");
    expect(distanceLabel(15)).toBe("À environ 15 km");
  });

  it("formats relative dates for lists", () => {
    const now = new Date(2026, 11, 16, 18, 0);
    expect(relativeLabel(new Date(2026, 11, 16, 9, 5).toISOString(), now)).toBe("09:05");
    expect(relativeLabel(new Date(2026, 11, 15, 22, 0).toISOString(), now)).toBe("hier");
    expect(relativeLabel(new Date(2026, 10, 2, 12, 0).toISOString(), now)).toBe("02/11");
  });
});
