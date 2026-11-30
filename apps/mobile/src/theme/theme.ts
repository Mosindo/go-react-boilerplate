import { Platform } from "react-native";

// "Lueur" identity: warm ivory and ember in light mode, deep plum night in
// dark mode. Colors are chosen for >= 4.5:1 contrast on text.
const light = {
  background: "#FBF7F3",
  surface: "#FFFFFF",
  surfaceMuted: "#F4ECE6",
  surfaceRaised: "#FFFFFF",
  border: "#E9DDD4",
  text: "#221A1D",
  textMuted: "#6B5E63",
  textSubtle: "#8F8287",
  primary: "#B8452E",
  primaryPressed: "#9C3823",
  primarySoft: "#F7E2DA",
  onPrimary: "#FFFFFF",
  accent: "#5B2A4C",
  accentSoft: "#EFE3EC",
  like: "#B8452E",
  pass: "#6B5E63",
  success: "#2F7D5B",
  successSoft: "#E1F1E9",
  danger: "#B42318",
  dangerSoft: "#FDECEA",
  overlay: "rgba(23, 15, 19, 0.55)",
  scrim: "rgba(18, 10, 14, 0.72)",
  bubbleMine: "#B8452E",
  bubbleMineText: "#FFFFFF",
  bubbleTheirs: "#F1E8E2",
  bubbleTheirsText: "#221A1D"
};

export type Palette = typeof light;

const dark: Palette = {
  background: "#151013",
  surface: "#1F181C",
  surfaceMuted: "#2A2126",
  surfaceRaised: "#261E22",
  border: "#3A2F35",
  text: "#F6EFEB",
  textMuted: "#BCAEB4",
  textSubtle: "#94868C",
  primary: "#EE8467",
  primaryPressed: "#F59B81",
  primarySoft: "#3D2520",
  onPrimary: "#1A0F0B",
  accent: "#D8A7C8",
  accentSoft: "#35232F",
  like: "#EE8467",
  pass: "#BCAEB4",
  success: "#6FCB9F",
  successSoft: "#1C3329",
  danger: "#F97066",
  dangerSoft: "#3A1C1A",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.72)",
  bubbleMine: "#EE8467",
  bubbleMineText: "#1A0F0B",
  bubbleTheirs: "#2A2126",
  bubbleTheirsText: "#F6EFEB"
};

export const palettes = { light, dark };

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
  md: 14,
  lg: 20,
  xl: 28,
  pill: 999
} as const;

export const fonts = {
  display: Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" }),
  body: Platform.select({ ios: "System", android: "sans-serif", default: "system-ui, -apple-system, 'Segoe UI', sans-serif" })
};

export const type = {
  display: { fontFamily: fonts.display, fontSize: 34, lineHeight: 40, fontWeight: "600" as const },
  title: { fontFamily: fonts.display, fontSize: 26, lineHeight: 32, fontWeight: "600" as const },
  heading: { fontFamily: fonts.body, fontSize: 18, lineHeight: 24, fontWeight: "700" as const },
  body: { fontFamily: fonts.body, fontSize: 16, lineHeight: 23, fontWeight: "400" as const },
  label: { fontFamily: fonts.body, fontSize: 14, lineHeight: 19, fontWeight: "600" as const },
  caption: { fontFamily: fonts.body, fontSize: 13, lineHeight: 18, fontWeight: "400" as const }
};

export type TypeVariant = keyof typeof type;
