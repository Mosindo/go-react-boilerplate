/**
 * Accord visual identity: warm, adult and calm. A cream/ink base with a
 * terracotta accent and a sage secondary. Every color has a light and a dark
 * variant; components only read semantic tokens.
 */
export type Palette = {
  background: string;
  surface: string;
  surfaceAlt: string;
  surfaceRaised: string;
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
  danger: string;
  dangerSoft: string;
  success: string;
  overlay: string;
  scrim: string;
  shadow: string;
};

const light: Palette = {
  background: "#FBF7F3",
  surface: "#FFFFFF",
  surfaceAlt: "#F4EDE7",
  surfaceRaised: "#FFFFFF",
  border: "#E9DFD7",
  text: "#241A20",
  textMuted: "#6F6169",
  textSubtle: "#9C8F95",
  primary: "#D2553C",
  primaryPressed: "#B9462F",
  primarySoft: "#FBE6DF",
  onPrimary: "#FFFFFF",
  accent: "#3E7C6B",
  accentSoft: "#E1EFEA",
  danger: "#C0392B",
  dangerSoft: "#FBE4E1",
  success: "#2F7D5B",
  overlay: "rgba(36, 26, 32, 0.55)",
  scrim: "rgba(20, 12, 16, 0.72)",
  shadow: "#2B1A22"
};

const dark: Palette = {
  background: "#151013",
  surface: "#1F181C",
  surfaceAlt: "#2A2126",
  surfaceRaised: "#2E252A",
  border: "#3A2F35",
  text: "#F7EFEA",
  textMuted: "#BBAEB4",
  textSubtle: "#8C7F86",
  primary: "#EE7558",
  primaryPressed: "#D9644A",
  primarySoft: "#3B241F",
  onPrimary: "#1A1013",
  accent: "#74B8A3",
  accentSoft: "#1F3530",
  danger: "#F0705F",
  dangerSoft: "#3A1F1C",
  success: "#6CC49B",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.78)",
  shadow: "#000000"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 28, xxl: 40 } as const;
export const radius = { sm: 10, md: 16, lg: 22, xl: 30, pill: 999 } as const;

export const type = {
  display: { fontSize: 34, lineHeight: 40, fontWeight: "700" as const, letterSpacing: -0.8 },
  title: { fontSize: 26, lineHeight: 32, fontWeight: "700" as const, letterSpacing: -0.5 },
  heading: { fontSize: 19, lineHeight: 25, fontWeight: "600" as const, letterSpacing: -0.2 },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const },
  caption: { fontSize: 13, lineHeight: 18, fontWeight: "400" as const },
  overline: {
    fontSize: 12,
    lineHeight: 16,
    fontWeight: "700" as const,
    letterSpacing: 1,
    textTransform: "uppercase" as const
  }
};

export type Theme = {
  dark: boolean;
  colors: Palette;
  spacing: typeof spacing;
  radius: typeof radius;
  type: typeof type;
};

export const lightTheme: Theme = { dark: false, colors: light, spacing, radius, type };
export const darkTheme: Theme = { dark: true, colors: dark, spacing, radius, type };
