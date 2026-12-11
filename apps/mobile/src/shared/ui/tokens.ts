// "Lueur" identity: a warm, low-light palette (deep aubergine night + ember glow).
export const colors = {
  primary: "#FF7A59",
  primarySoft: "#3B2228",
  primaryBorder: "#6B3A33",
  primaryForeground: "#1A0F12",
  secondary: "#F2C27B",
  secondarySoft: "#33291C",
  background: "#14101A",
  backgroundElevated: "#1D1724",
  surface: "#231C2B",
  surfaceMuted: "#2A2233",
  surfaceSubtle: "#31283B",
  surfaceAccent: "#3A2530",
  border: "#3A3044",
  borderStrong: "#54465F",
  text: "#F7EEE6",
  textMuted: "#B9ACBC",
  textSubtle: "#8C7F91",
  success: "#5FD3A0",
  successSoft: "#173328",
  successBorder: "#24533F",
  warning: "#F2C27B",
  warningSoft: "#3A2F1C",
  warningBorder: "#5E4A26",
  danger: "#FF6B6B",
  dangerSoft: "#3A1D22",
  dangerBorder: "#6A2B33",
  like: "#FF7A59",
  pass: "#B9ACBC",
  inverse: "#1A0F12",
  overlay: "rgba(8, 5, 12, 0.72)",
  scrim: "rgba(10, 6, 14, 0.55)"
} as const;

export const spacing = {
  xxs: 4,
  xs: 6,
  sm: 10,
  md: 14,
  lg: 18,
  xl: 24,
  xxl: 32,
  xxxl: 40
} as const;

export const radii = {
  xs: 8,
  sm: 10,
  md: 14,
  lg: 20,
  xl: 28,
  pill: 999
} as const;

export const fontSizes = {
  xxs: 11,
  xs: 12,
  sm: 14,
  md: 16,
  lg: 20,
  xl: 28,
  xxl: 36
} as const;

export const fontWeights = {
  regular: "400",
  medium: "500",
  semibold: "600",
  bold: "700"
} as const;

export const typography = {
  body: {
    fontSize: 15,
    lineHeight: 24,
    letterSpacing: -0.1
  },
  label: {
    fontSize: 13,
    lineHeight: 18,
    letterSpacing: 0.1
  },
  title: {
    fontSize: fontSizes.xxl,
    lineHeight: 40,
    letterSpacing: -1
  },
  heading: {
    fontSize: 22,
    lineHeight: 28,
    letterSpacing: -0.5
  },
  caption: {
    fontSize: fontSizes.xs,
    lineHeight: 16,
    letterSpacing: 0
  },
  eyebrow: {
    fontSize: fontSizes.xxs,
    lineHeight: 16,
    letterSpacing: 1.3,
    textTransform: "uppercase" as const
  },
  button: {
    fontSize: 15,
    lineHeight: 20,
    letterSpacing: -0.2
  }
} as const;

export const controls = {
  button: {
    sm: 40,
    md: 50,
    lg: 56
  },
  input: {
    md: 52,
    multiline: 128
  },
  avatar: {
    sm: 40,
    md: 44,
    lg: 56
  }
} as const;

export const shadows = {
  card: {
    shadowColor: "#000000",
    shadowOpacity: 0.35,
    shadowRadius: 24,
    shadowOffset: { width: 0, height: 10 },
    elevation: 4
  },
  floating: {
    shadowColor: "#000000",
    shadowOpacity: 0.45,
    shadowRadius: 30,
    shadowOffset: { width: 0, height: 14 },
    elevation: 8
  },
  focus: {
    shadowColor: "#FF7A59",
    shadowOpacity: 0.16,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: 0 },
    elevation: 0
  }
} as const;

export const ui = {
  colors,
  spacing,
  radii,
  fontSizes,
  fontWeights,
  typography,
  controls,
  shadows
} as const;

export type ColorToken = keyof typeof colors;
export type TypographyToken = keyof typeof typography;
