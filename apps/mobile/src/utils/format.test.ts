import { formatDistance, formatMessageTime, formatRelative, genderLabel } from "./format";

const NOW = new Date(2026, 11, 5, 15, 30);

describe("format", () => {
  it("shows approximate distances only", () => {
    expect(formatDistance(null)).toBeNull();
    expect(formatDistance(1)).toBe("À moins de 2 km");
    expect(formatDistance(15)).toBe("À 15 km");
  });

  it("formats message times relative to today", () => {
    expect(formatMessageTime(new Date(2026, 11, 5, 9, 5).toISOString(), NOW)).toBe("09:05");
    expect(formatMessageTime(new Date(2026, 11, 4, 22, 0).toISOString(), NOW)).toBe("Hier 22:00");
    expect(formatMessageTime(new Date(2026, 2, 12, 8, 0).toISOString(), NOW)).toBe("12 mars 08:00");
  });

  it("formats relative times", () => {
    expect(formatRelative(new Date(2026, 11, 5, 15, 29, 40).toISOString(), NOW)).toBe("à l'instant");
    expect(formatRelative(new Date(2026, 11, 5, 15, 0).toISOString(), NOW)).toBe("30 min");
    expect(formatRelative(new Date(2026, 11, 5, 11, 0).toISOString(), NOW)).toBe("4 h");
    expect(formatRelative(new Date(2026, 11, 4, 11, 0).toISOString(), NOW)).toBe("hier");
  });

  it("labels genders in French", () => {
    expect(genderLabel("nonbinary")).toBe("Non-binaire");
  });
});
