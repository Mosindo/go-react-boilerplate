/**
 * Meetsme design tokens: warm, minimal, adult. A terracotta accent on cream
 * (light) or on deep aubergine-black (dark).
 */
export type Palette = {
  background: string;
  surface: string;
  surfaceMuted: string;
  elevated: string;
  border: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  primary: string;
  primaryPressed: string;
  primarySoft: string;
  onPrimary: string;
  like: string;
  pass: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
};

export const lightPalette: Palette = {
  background: "#FBF7F3",
  surface: "#FFFFFF",
  surfaceMuted: "#F3ECE6",
  elevated: "#FFFFFF",
  border: "#E9DFD7",
  text: "#221B1E",
  textMuted: "#6B6064",
  textSubtle: "#9A8F93",
  primary: "#C4553A",
  primaryPressed: "#A94631",
  primarySoft: "#F7E4DC",
  onPrimary: "#FFFFFF",
  like: "#C4553A",
  pass: "#3B3236",
  success: "#2F7A57",
  successSoft: "#E2F1E9",
  danger: "#B3261E",
  dangerSoft: "#FBE4E2",
  overlay: "rgba(26, 18, 21, 0.45)",
  scrim: "rgba(20, 12, 15, 0.72)"
};

export const darkPalette: Palette = {
  background: "#141012",
  surface: "#1D181A",
  surfaceMuted: "#272123",
  elevated: "#2A2326",
  border: "#3A3135",
  text: "#F6EFEA",
  textMuted: "#B3A7AB",
  textSubtle: "#857A7E",
  primary: "#E07A5F",
  primaryPressed: "#C9664D",
  primarySoft: "#3B2621",
  onPrimary: "#1B1012",
  like: "#E07A5F",
  pass: "#E9E1DC",
  success: "#6CC49A",
  successSoft: "#1D3328",
  danger: "#F2867C",
  dangerSoft: "#3D1F1D",
  overlay: "rgba(0, 0, 0, 0.55)",
  scrim: "rgba(0, 0, 0, 0.75)"
};

export const spacing = {
  xxs: 4,
  xs: 8,
  sm: 12,
  md: 16,
  lg: 20,
  xl: 28,
  xxl: 40
} as const;

export const radii = {
  sm: 10,
  md: 16,
  lg: 22,
  xl: 30,
  pill: 999
} as const;

export const typography = {
  display: { fontSize: 34, lineHeight: 40, fontWeight: "700" as const, letterSpacing: -0.8 },
  title: { fontSize: 26, lineHeight: 32, fontWeight: "700" as const, letterSpacing: -0.5 },
  heading: { fontSize: 19, lineHeight: 25, fontWeight: "600" as const, letterSpacing: -0.2 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const, letterSpacing: 0 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const, letterSpacing: 0.1 },
  caption: { fontSize: 13, lineHeight: 17, fontWeight: "400" as const, letterSpacing: 0.1 },
  overline: { fontSize: 11, lineHeight: 14, fontWeight: "700" as const, letterSpacing: 1.2 }
} as const;

export type TypographyVariant = keyof typeof typography;
