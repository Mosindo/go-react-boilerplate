import { dayLabel, distanceLabel, listTime, relativeTime } from "../format";

const now = new Date(2026, 5, 15, 18, 30);

describe("format helpers", () => {
  it("labels distances approximately", () => {
    expect(distanceLabel(null)).toBeNull();
    expect(distanceLabel(1)).toBe("Less than 1 km away");
    expect(distanceLabel(12)).toBe("12 km away");
  });

  it("formats list timestamps", () => {
    expect(listTime(new Date(2026, 5, 15, 9, 5).toISOString(), now)).toBe("09:05");
    expect(listTime(new Date(2026, 5, 14, 9, 5).toISOString(), now)).toBe("Yesterday");
    expect(listTime(new Date(2026, 4, 1).toISOString(), now)).toBe("01/05");
  });

  it("formats day separators and relative times", () => {
    expect(dayLabel(new Date(2026, 5, 15, 1).toISOString(), now)).toBe("Today");
    expect(dayLabel(new Date(2026, 0, 2).toISOString(), now)).toBe("2 Jan 2026");
    expect(relativeTime(new Date(2026, 5, 15, 18, 29, 40).toISOString(), now)).toBe("just now");
    expect(relativeTime(new Date(2026, 5, 15, 16, 30).toISOString(), now)).toBe("2 h ago");
  });
});
