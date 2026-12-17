// Lueur design tokens. Warm, adult and calm: terracotta accent on cream in
// light mode, ember on deep plum-black in dark mode.

export type Palette = {
  background: string;
  surface: string;
  surfaceAlt: string;
  elevated: string;
  border: string;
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
  danger: string;
  dangerSoft: string;
  warning: string;
  overlay: string;
  scrim: string;
  shadow: string;
};

export const lightPalette: Palette = {
  background: "#FBF6F1",
  surface: "#FFFFFF",
  surfaceAlt: "#F4ECE5",
  elevated: "#FFFFFF",
  border: "#E9DDD3",
  text: "#22181C",
  textMuted: "#6F6066",
  textSubtle: "#A1939A",
  primary: "#D4634A",
  primaryPressed: "#B9523B",
  primarySoft: "#F9E3DB",
  onPrimary: "#FFFFFF",
  accent: "#5B2A4D",
  like: "#D4634A",
  pass: "#6F6066",
  success: "#2F7D5B",
  danger: "#C0392B",
  dangerSoft: "#FBE4E1",
  warning: "#B7791F",
  overlay: "rgba(34, 24, 28, 0.45)",
  scrim: "rgba(20, 12, 16, 0.85)",
  shadow: "#3B2129"
};

export const darkPalette: Palette = {
  background: "#140F12",
  surface: "#1E171B",
  surfaceAlt: "#2A2025",
  elevated: "#251C21",
  border: "#3A2D33",
  text: "#F6EEE9",
  textMuted: "#BBA9B0",
  textSubtle: "#87757D",
  primary: "#EE8A6E",
  primaryPressed: "#D9765B",
  primarySoft: "#3A2420",
  onPrimary: "#1A0F0C",
  accent: "#D7A6C8",
  like: "#EE8A6E",
  pass: "#BBA9B0",
  success: "#5FC195",
  danger: "#F07467",
  dangerSoft: "#3D1E1C",
  warning: "#E0B060",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(10, 6, 8, 0.9)",
  shadow: "#000000"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 24, xxl: 32, xxxl: 48 } as const;

export const radii = { sm: 10, md: 14, lg: 20, xl: 28, pill: 999 } as const;

export const type = {
  display: { fontSize: 34, lineHeight: 40, fontWeight: "700" as const, letterSpacing: -0.8 },
  title: { fontSize: 26, lineHeight: 32, fontWeight: "700" as const, letterSpacing: -0.5 },
  heading: { fontSize: 20, lineHeight: 26, fontWeight: "600" as const, letterSpacing: -0.3 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const, letterSpacing: 0 },
  bodyStrong: { fontSize: 16, lineHeight: 23, fontWeight: "600" as const, letterSpacing: 0 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const, letterSpacing: 0.1 },
  caption: { fontSize: 13, lineHeight: 17, fontWeight: "400" as const, letterSpacing: 0.1 },
  overline: { fontSize: 12, lineHeight: 16, fontWeight: "700" as const, letterSpacing: 1.2 }
} as const;

export type TypeVariant = keyof typeof type;
