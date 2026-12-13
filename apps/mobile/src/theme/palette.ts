/**
 * Meetsme visual identity: warm ivory and plum ink, a terracotta accent and
 * a sage secondary. Contrast of text/background pairs targets WCAG AA.
 */
export type Palette = {
  background: string;
  surface: string;
  surfaceAlt: string;
  surfaceRaised: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  border: string;
  borderStrong: string;
  primary: string;
  primaryPressed: string;
  primarySoft: string;
  onPrimary: string;
  accent: string;
  accentSoft: string;
  onAccent: string;
  danger: string;
  dangerSoft: string;
  success: string;
  overlay: string;
  scrim: string;
  onPhoto: string;
};

export const lightPalette: Palette = {
  background: "#FBF7F4",
  surface: "#FFFFFF",
  surfaceAlt: "#F3ECE7",
  surfaceRaised: "#FFFFFF",
  text: "#231A1F",
  textMuted: "#6B5D65",
  textSubtle: "#8E8088",
  border: "#E8DFD9",
  borderStrong: "#D3C6BE",
  primary: "#B4472E",
  primaryPressed: "#963A25",
  primarySoft: "#F7E4DD",
  onPrimary: "#FFFFFF",
  accent: "#3E6B5A",
  accentSoft: "#E1ECE6",
  onAccent: "#FFFFFF",
  danger: "#B42318",
  dangerSoft: "#FDECEA",
  success: "#2F7D5B",
  overlay: "rgba(35, 26, 31, 0.45)",
  scrim: "rgba(20, 14, 18, 0.62)",
  onPhoto: "#FFFFFF"
};

export const darkPalette: Palette = {
  background: "#141014",
  surface: "#1E181C",
  surfaceAlt: "#2A2227",
  surfaceRaised: "#261F23",
  text: "#F5EEEA",
  textMuted: "#B9ACB3",
  textSubtle: "#8F828A",
  border: "#3A3036",
  borderStrong: "#54474E",
  primary: "#E8866B",
  primaryPressed: "#D46F54",
  primarySoft: "#3B2520",
  onPrimary: "#1E0F0B",
  accent: "#8FC1AC",
  accentSoft: "#1F3029",
  onAccent: "#0F1C17",
  danger: "#F97066",
  dangerSoft: "#3A1A17",
  success: "#6CC59A",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(10, 7, 9, 0.7)",
  onPhoto: "#FFFFFF"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 24, xxl: 32, xxxl: 48 } as const;
export const radii = { sm: 10, md: 14, lg: 20, xl: 28, pill: 999 } as const;
