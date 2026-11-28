/**
 * Braise design tokens. A warm, low-glare dark palette: deep plum-charcoal
 * surfaces, an ember accent for intent (like, send, primary actions) and a
 * muted gold for highlights. Contrast pairs meet WCAG AA for body text.
 */
export const colors = {
  background: "#141013",
  backgroundElevated: "#1b1519",
  surface: "#221b20",
  surfaceMuted: "#2a2228",
  surfaceStrong: "#342a31",
  border: "#3a3037",
  borderStrong: "#54454f",
  text: "#f7efea",
  textMuted: "#c2b4b1",
  textSubtle: "#8f8285",
  primary: "#ff7a59",
  primaryPressed: "#e8623f",
  primarySoft: "rgba(255, 122, 89, 0.14)",
  primaryBorder: "rgba(255, 122, 89, 0.42)",
  onPrimary: "#1d0f0b",
  accent: "#f2b35e",
  accentSoft: "rgba(242, 179, 94, 0.16)",
  pass: "#a7b0c0",
  success: "#7fd1a8",
  successSoft: "rgba(127, 209, 168, 0.14)",
  danger: "#ff6b6b",
  dangerSoft: "rgba(255, 107, 107, 0.14)",
  overlay: "rgba(10, 7, 9, 0.78)",
  scrim: "rgba(10, 7, 9, 0.55)",
  white: "#ffffff",
  black: "#000000"
} as const;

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
  bodyStrong: { fontSize: 16, lineHeight: 23, fontWeight: "600", letterSpacing: -0.1 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600", letterSpacing: 0 },
  caption: { fontSize: 13, lineHeight: 18, fontWeight: "400", letterSpacing: 0 },
  overline: { fontSize: 12, lineHeight: 16, fontWeight: "700", letterSpacing: 1.2, textTransform: "uppercase" }
} as const;

export const shadows = {
  card: {
    shadowColor: colors.black,
    shadowOpacity: 0.35,
    shadowRadius: 24,
    shadowOffset: { width: 0, height: 12 },
    elevation: 8
  },
  soft: {
    shadowColor: colors.black,
    shadowOpacity: 0.25,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: 6 },
    elevation: 4
  }
} as const;

export const layout = {
  maxContentWidth: 560,
  hitSlop: { top: 10, bottom: 10, left: 10, right: 10 }
} as const;

export type TypographyVariant = keyof typeof typography;
