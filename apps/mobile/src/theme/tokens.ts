import { Platform } from "react-native";

/**
 * Braise design tokens. Dark, warm and quiet: an ember accent on charcoal,
 * cream text, a serif display face for warmth. All UI reads from here.
 */
export const colors = {
  background: "#14100F",
  surface: "#1E1816",
  surfaceRaised: "#28201D",
  surfacePressed: "#332824",
  border: "#3A2F2B",
  borderStrong: "#54443E",
  text: "#F6EDE6",
  textMuted: "#BBAA9F",
  textSubtle: "#8C7C72",
  accent: "#F0643C",
  accentPressed: "#D4522D",
  accentSoft: "rgba(240, 100, 60, 0.16)",
  accentText: "#1A0F0B",
  gold: "#E9B872",
  goldSoft: "rgba(233, 184, 114, 0.14)",
  success: "#7BC59B",
  successSoft: "rgba(123, 197, 155, 0.14)",
  danger: "#F06A6A",
  dangerSoft: "rgba(240, 106, 106, 0.14)",
  overlay: "rgba(10, 7, 6, 0.72)",
  scrim: "rgba(10, 7, 6, 0.55)",
  white: "#FFFFFF"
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

const serif = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

export const fonts = {
  display: serif,
  body: Platform.select({
    ios: "System",
    android: "sans-serif",
    default: "system-ui, -apple-system, 'Segoe UI', sans-serif"
  })
} as const;

export const typography = {
  display: { fontFamily: fonts.display, fontSize: 34, lineHeight: 40, letterSpacing: -0.5 },
  title: { fontFamily: fonts.display, fontSize: 26, lineHeight: 32, letterSpacing: -0.3 },
  heading: { fontFamily: fonts.body, fontSize: 18, lineHeight: 24, fontWeight: "700" as const },
  body: { fontFamily: fonts.body, fontSize: 16, lineHeight: 23 },
  label: { fontFamily: fonts.body, fontSize: 14, lineHeight: 19, fontWeight: "600" as const },
  caption: { fontFamily: fonts.body, fontSize: 13, lineHeight: 17 },
  micro: { fontFamily: fonts.body, fontSize: 11, lineHeight: 14, fontWeight: "700" as const, letterSpacing: 0.8 }
} as const;

export type TypographyVariant = keyof typeof typography;

export const shadow = Platform.select({
  web: { boxShadow: "0 12px 32px rgba(0,0,0,0.35)" },
  default: {
    shadowColor: "#000",
    shadowOpacity: 0.35,
    shadowRadius: 18,
    shadowOffset: { width: 0, height: 10 },
    elevation: 8
  }
});

export const hitSlop = { top: 8, bottom: 8, left: 8, right: 8 } as const;
