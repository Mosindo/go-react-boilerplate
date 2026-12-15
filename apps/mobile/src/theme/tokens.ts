import { Platform } from "react-native";

export type Palette = {
  background: string;
  surface: string;
  surfaceRaised: string;
  surfaceMuted: string;
  border: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  primary: string;
  primaryPressed: string;
  primarySoft: string;
  onPrimary: string;
  accent: string;
  accentSoft: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  cardScrim: string;
};

// Meetsme identity: warm ivory and ink, with an ember accent and a deep plum
// secondary. Calm, adult, readable.
export const lightPalette: Palette = {
  background: "#FBF7F4",
  surface: "#FFFFFF",
  surfaceRaised: "#FFFFFF",
  surfaceMuted: "#F4EDE8",
  border: "#ECE2DC",
  text: "#1F1A1D",
  textMuted: "#6E6268",
  textSubtle: "#9A8E94",
  primary: "#D2553D",
  primaryPressed: "#B6442F",
  primarySoft: "#FBE6DF",
  onPrimary: "#FFFFFF",
  accent: "#5B3A5E",
  accentSoft: "#EFE6F0",
  success: "#2E7D5B",
  successSoft: "#E3F2EA",
  danger: "#C2362B",
  dangerSoft: "#FBE4E1",
  overlay: "rgba(20, 14, 18, 0.55)",
  cardScrim: "rgba(16, 10, 14, 0.62)"
};

export const darkPalette: Palette = {
  background: "#141013",
  surface: "#1D171B",
  surfaceRaised: "#261F24",
  surfaceMuted: "#2C2329",
  border: "#362B32",
  text: "#F5EEEA",
  textMuted: "#B3A5AC",
  textSubtle: "#85777E",
  primary: "#EE7258",
  primaryPressed: "#D9604A",
  primarySoft: "#3B231E",
  onPrimary: "#1A0F0C",
  accent: "#C9A3CC",
  accentSoft: "#33263A",
  success: "#5FBF8F",
  successSoft: "#1C2E25",
  danger: "#F2766B",
  dangerSoft: "#3A1E1C",
  overlay: "rgba(0, 0, 0, 0.65)",
  cardScrim: "rgba(0, 0, 0, 0.66)"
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
  lg: 24,
  xl: 32,
  pill: 999
} as const;

const displayFamily = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

export const typography = {
  display: { fontFamily: displayFamily, fontSize: 34, lineHeight: 40, fontWeight: "700" as const, letterSpacing: -0.5 },
  title: { fontFamily: displayFamily, fontSize: 26, lineHeight: 32, fontWeight: "700" as const, letterSpacing: -0.3 },
  heading: { fontSize: 19, lineHeight: 26, fontWeight: "700" as const, letterSpacing: -0.2 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const },
  bodyStrong: { fontSize: 16, lineHeight: 23, fontWeight: "600" as const },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const },
  caption: { fontSize: 13, lineHeight: 18, fontWeight: "400" as const },
  micro: { fontSize: 11, lineHeight: 14, fontWeight: "700" as const, letterSpacing: 0.8, textTransform: "uppercase" as const }
};

export type TypographyVariant = keyof typeof typography;

export type Theme = {
  dark: boolean;
  colors: Palette;
  spacing: typeof spacing;
  radii: typeof radii;
  typography: typeof typography;
};

export function buildTheme(dark: boolean): Theme {
  return { dark, colors: dark ? darkPalette : lightPalette, spacing, radii, typography };
}
