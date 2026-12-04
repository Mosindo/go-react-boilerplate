// Lueur visual identity: warm terracotta accent on ivory (light) or deep
// plum-night (dark). Contrast pairs are chosen to meet WCAG AA for text.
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
  primaryText: string;
  primarySoft: string;
  accent: string;
  like: string;
  pass: string;
  danger: string;
  dangerSoft: string;
  success: string;
  overlay: string;
  scrim: string;
  shadow: string;
};

export const lightPalette: Palette = {
  background: "#FBF6F1",
  surface: "#FFFFFF",
  surfaceRaised: "#FFFFFF",
  surfaceMuted: "#F3EBE3",
  border: "#E8DDD2",
  text: "#2A1F2D",
  textMuted: "#6E6170",
  textSubtle: "#9A8E9B",
  primary: "#C4553F",
  primaryText: "#FFFFFF",
  primarySoft: "#F8E3DC",
  accent: "#7A4E8C",
  like: "#2F9E77",
  pass: "#8E7F90",
  danger: "#C23B3B",
  dangerSoft: "#FBE4E2",
  success: "#2F9E77",
  overlay: "rgba(42, 31, 45, 0.55)",
  scrim: "rgba(20, 12, 22, 0.92)",
  shadow: "#2A1F2D"
};

export const darkPalette: Palette = {
  background: "#17121A",
  surface: "#211A25",
  surfaceRaised: "#2A2230",
  surfaceMuted: "#2F2635",
  border: "#3A3040",
  text: "#F5EEF3",
  textMuted: "#BDB0BF",
  textSubtle: "#8D8090",
  primary: "#E2725B",
  primaryText: "#1B1013",
  primarySoft: "#43262A",
  accent: "#C39BD3",
  like: "#4CC498",
  pass: "#A897AA",
  danger: "#F07167",
  dangerSoft: "#45201F",
  success: "#4CC498",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.9)",
  shadow: "#000000"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 24, xxl: 32, xxxl: 48 } as const;
export const radii = { sm: 10, md: 14, lg: 20, xl: 28, pill: 999 } as const;

export const typography = {
  display: { fontSize: 32, lineHeight: 38, fontWeight: "700" as const, letterSpacing: -0.8 },
  title: { fontSize: 24, lineHeight: 30, fontWeight: "700" as const, letterSpacing: -0.4 },
  heading: { fontSize: 18, lineHeight: 24, fontWeight: "600" as const, letterSpacing: -0.2 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "500" as const },
  caption: { fontSize: 12, lineHeight: 16, fontWeight: "400" as const }
} as const;

export type TypographyVariant = keyof typeof typography;
