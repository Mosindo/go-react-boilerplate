// Lueur design tokens. Warm, adult and minimal: cream & ink surfaces, a single
// rosewood accent, generous radii and calm motion.

export type Palette = {
  background: string;
  surface: string;
  surfaceMuted: string;
  surfaceRaised: string;
  border: string;
  borderStrong: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  primary: string;
  primaryPressed: string;
  primarySoft: string;
  onPrimary: string;
  accent: string;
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
  background: "#FAF6F2",
  surface: "#FFFFFF",
  surfaceMuted: "#F2EBE5",
  surfaceRaised: "#FFFFFF",
  border: "#E8DED6",
  borderStrong: "#D6C7BB",
  text: "#221A20",
  textMuted: "#6E6168",
  textSubtle: "#9C8F95",
  primary: "#B4475C",
  primaryPressed: "#9A3A4E",
  primarySoft: "#F7E4E7",
  onPrimary: "#FFFFFF",
  accent: "#E9A36A",
  like: "#B4475C",
  pass: "#6E6168",
  success: "#2F7D5B",
  successSoft: "#E3F2EA",
  danger: "#C0392B",
  dangerSoft: "#FBE7E4",
  overlay: "rgba(24, 16, 20, 0.55)",
  scrim: "rgba(0, 0, 0, 0.45)"
};

export const darkPalette: Palette = {
  background: "#151113",
  surface: "#1F191C",
  surfaceMuted: "#2A2226",
  surfaceRaised: "#2A2226",
  border: "#342A2F",
  borderStrong: "#4A3E44",
  text: "#F5EEE9",
  textMuted: "#B8AAB0",
  textSubtle: "#857880",
  primary: "#E07A8E",
  primaryPressed: "#C9667A",
  primarySoft: "#3A2229",
  onPrimary: "#1B1115",
  accent: "#F0B583",
  like: "#E07A8E",
  pass: "#B8AAB0",
  success: "#6CC59C",
  successSoft: "#1C3329",
  danger: "#F07D6E",
  dangerSoft: "#3B1F1B",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.55)"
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
  sm: 10,
  md: 14,
  lg: 20,
  xl: 28,
  pill: 999
} as const;

export const typography = {
  display: { fontSize: 34, lineHeight: 40, fontWeight: "700", letterSpacing: -0.8 },
  title: { fontSize: 26, lineHeight: 32, fontWeight: "700", letterSpacing: -0.5 },
  heading: { fontSize: 20, lineHeight: 26, fontWeight: "600", letterSpacing: -0.3 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400", letterSpacing: -0.1 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600", letterSpacing: 0 },
  caption: { fontSize: 13, lineHeight: 18, fontWeight: "400", letterSpacing: 0 },
  overline: { fontSize: 12, lineHeight: 16, fontWeight: "700", letterSpacing: 1.2 }
} as const;

export type TypographyVariant = keyof typeof typography;

export const motion = {
  fast: 150,
  base: 220,
  slow: 320
} as const;
