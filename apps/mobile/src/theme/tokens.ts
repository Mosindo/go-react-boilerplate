export type ColorTokens = {
  background: string;
  surface: string;
  surfaceMuted: string;
  surfaceRaised: string;
  border: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  accent: string;
  accentSoft: string;
  accentText: string;
  onAccent: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
  shadow: string;
};

export const lightColors: ColorTokens = {
  background: "#FBF7F3",
  surface: "#FFFFFF",
  surfaceMuted: "#F4EDE7",
  surfaceRaised: "#FFFFFF",
  border: "#EAE0D8",
  text: "#1F1A17",
  textMuted: "#6F6560",
  textSubtle: "#9C918A",
  accent: "#D9654B",
  accentSoft: "#F6DED6",
  accentText: "#A8432D",
  onAccent: "#FFFFFF",
  success: "#5E8C6A",
  successSoft: "#E3EEE5",
  danger: "#C2412D",
  dangerSoft: "#F8E1DC",
  overlay: "rgba(31, 26, 23, 0.45)",
  scrim: "rgba(20, 16, 14, 0.62)",
  shadow: "#2B1C14"
};

export const darkColors: ColorTokens = {
  background: "#14100E",
  surface: "#1F1916",
  surfaceMuted: "#2A221E",
  surfaceRaised: "#2A221E",
  border: "#3A302B",
  text: "#F4EDE8",
  textMuted: "#A79C95",
  textSubtle: "#7D726B",
  accent: "#E8795F",
  accentSoft: "#3D2620",
  accentText: "#F2A28E",
  onAccent: "#1A0F0B",
  success: "#86B592",
  successSoft: "#223025",
  danger: "#E86A55",
  dangerSoft: "#3A1F1A",
  overlay: "rgba(0, 0, 0, 0.55)",
  scrim: "rgba(0, 0, 0, 0.7)",
  shadow: "#000000"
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
  sm: 12,
  md: 16,
  lg: 20,
  xl: 28,
  pill: 999
} as const;

export const typography = {
  display: { fontSize: 34, lineHeight: 40, fontWeight: "700", letterSpacing: -0.8 },
  title: { fontSize: 26, lineHeight: 32, fontWeight: "700", letterSpacing: -0.5 },
  heading: { fontSize: 19, lineHeight: 25, fontWeight: "600", letterSpacing: -0.2 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400", letterSpacing: 0 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600", letterSpacing: 0 },
  caption: { fontSize: 12, lineHeight: 16, fontWeight: "500", letterSpacing: 0.2 }
} as const;

export type TypographyVariant = keyof typeof typography;

export type Theme = {
  dark: boolean;
  colors: ColorTokens;
  spacing: typeof spacing;
  radii: typeof radii;
  typography: typeof typography;
};
