export type ThemeColors = {
  background: string;
  surface: string;
  surfaceMuted: string;
  surfaceRaised: string;
  border: string;
  borderStrong: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  accent: string;
  accentPressed: string;
  accentSoft: string;
  onAccent: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
  like: string;
  pass: string;
};

export const lightColors: ThemeColors = {
  background: "#FBF6F0",
  surface: "#FFFFFF",
  surfaceMuted: "#F3EBE2",
  surfaceRaised: "#FFFFFF",
  border: "#E8DDD1",
  borderStrong: "#D2C2B2",
  text: "#2A1A22",
  textMuted: "#6B5560",
  textSubtle: "#9A8790",
  accent: "#BF4F26",
  accentPressed: "#A4421F",
  accentSoft: "#F7E1D5",
  onAccent: "#FFFFFF",
  success: "#2B7655",
  successSoft: "#DFF1E8",
  danger: "#B3261E",
  dangerSoft: "#FBE4E1",
  overlay: "rgba(26, 18, 24, 0.55)",
  scrim: "rgba(20, 12, 18, 0.72)",
  like: "#BF4F26",
  pass: "#6B5560"
};

export const darkColors: ThemeColors = {
  background: "#17101A",
  surface: "#221822",
  surfaceMuted: "#2E222D",
  surfaceRaised: "#2A1F29",
  border: "#3B2D39",
  borderStrong: "#55424F",
  text: "#F6EDE7",
  textMuted: "#C2AFB7",
  textSubtle: "#8E7A85",
  accent: "#E8845A",
  accentPressed: "#D06F47",
  accentSoft: "#3D2520",
  onAccent: "#1D1015",
  success: "#6CC79A",
  successSoft: "#1E3229",
  danger: "#F28B82",
  dangerSoft: "#3A1F1E",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(10, 6, 10, 0.78)",
  like: "#E8845A",
  pass: "#C2AFB7"
};

export const spacing = {
  xxs: 4,
  xs: 8,
  sm: 12,
  md: 16,
  lg: 20,
  xl: 24,
  xxl: 32,
  xxxl: 48
} as const;

export const radii = {
  sm: 8,
  md: 14,
  lg: 20,
  xl: 28,
  pill: 999
} as const;

export const typography = {
  display: { fontSize: 34, lineHeight: 40, fontWeight: "700" as const, letterSpacing: -0.8 },
  title: { fontSize: 26, lineHeight: 32, fontWeight: "700" as const, letterSpacing: -0.5 },
  heading: { fontSize: 20, lineHeight: 26, fontWeight: "600" as const, letterSpacing: -0.3 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const, letterSpacing: -0.1 },
  bodyStrong: { fontSize: 16, lineHeight: 23, fontWeight: "600" as const, letterSpacing: -0.1 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const, letterSpacing: 0 },
  caption: { fontSize: 13, lineHeight: 18, fontWeight: "400" as const, letterSpacing: 0 },
  eyebrow: {
    fontSize: 12,
    lineHeight: 16,
    fontWeight: "600" as const,
    letterSpacing: 1.2,
    textTransform: "uppercase" as const
  }
} as const;

export type TypographyVariant = keyof typeof typography;
