// "Lueur" design tokens: a warm, low-light palette (deep plum night, cream
// text, ember accent). Contrast ratios target WCAG AA on the dark surfaces.
export const colors = {
  background: "#120E14",
  backgroundElevated: "#1A141E",
  surface: "#221A28",
  surfaceMuted: "#2A2131",
  surfaceSubtle: "#33283B",
  border: "#3A2E42",
  borderStrong: "#54445E",
  text: "#F7EFE8",
  textMuted: "#C9BBC4",
  textSubtle: "#9A8A96",
  primary: "#FF7A59",
  primaryPressed: "#E9664A",
  primarySoft: "#3A2023",
  primaryBorder: "#7A3A2D",
  onPrimary: "#1E0F0B",
  accent: "#E9B872",
  accentSoft: "#33281A",
  sage: "#9CC5B4",
  sageSoft: "#1E2D29",
  success: "#7BD8A6",
  successSoft: "#17302A",
  danger: "#FF6B7A",
  dangerSoft: "#3A1A22",
  dangerBorder: "#73303C",
  warning: "#F5C26B",
  warningSoft: "#352A16",
  overlay: "rgba(8, 5, 10, 0.78)",
  scrim: "rgba(10, 6, 12, 0.55)",
  transparent: "transparent",
  white: "#FFFFFF"
} as const;

export const spacing = {
  xxs: 4,
  xs: 6,
  sm: 10,
  md: 14,
  lg: 18,
  xl: 24,
  xxl: 32,
  xxxl: 44
} as const;

export const radii = {
  sm: 10,
  md: 14,
  lg: 20,
  xl: 28,
  pill: 999
} as const;

export const typography = {
  display: { fontSize: 34, lineHeight: 40, letterSpacing: -0.8, fontWeight: "700" as const },
  title: { fontSize: 26, lineHeight: 32, letterSpacing: -0.5, fontWeight: "700" as const },
  heading: { fontSize: 19, lineHeight: 25, letterSpacing: -0.2, fontWeight: "600" as const },
  body: { fontSize: 16, lineHeight: 23, letterSpacing: 0, fontWeight: "400" as const },
  label: { fontSize: 14, lineHeight: 19, letterSpacing: 0.1, fontWeight: "600" as const },
  caption: { fontSize: 13, lineHeight: 17, letterSpacing: 0.1, fontWeight: "400" as const },
  eyebrow: {
    fontSize: 12,
    lineHeight: 16,
    letterSpacing: 1.4,
    fontWeight: "700" as const,
    textTransform: "uppercase" as const
  }
} as const;

export const shadows = {
  card: {
    shadowColor: "#000000",
    shadowOpacity: 0.35,
    shadowRadius: 24,
    shadowOffset: { width: 0, height: 12 },
    elevation: 8
  },
  glow: {
    shadowColor: "#FF7A59",
    shadowOpacity: 0.35,
    shadowRadius: 18,
    shadowOffset: { width: 0, height: 6 },
    elevation: 6
  }
} as const;

export const layout = {
  maxContentWidth: 560,
  touchTarget: 48
} as const;

export type ColorToken = keyof typeof colors;
