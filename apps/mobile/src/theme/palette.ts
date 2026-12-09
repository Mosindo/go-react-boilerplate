import { Platform } from "react-native";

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
  plum: string;
  like: string;
  pass: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
};

// "Lueur" identity: warm ivory and deep aubergine, lit by an ember accent.
export const light: Palette = {
  background: "#FBF7F4",
  surface: "#FFFFFF",
  surfaceAlt: "#F4ECE7",
  surfaceRaised: "#FFFFFF",
  border: "#E9DFD9",
  text: "#241B1F",
  textMuted: "#6E6166",
  textSubtle: "#9C8F94",
  primary: "#D4553A",
  primaryPressed: "#B9452D",
  primarySoft: "#FBE4DC",
  onPrimary: "#FFFFFF",
  accent: "#E99A3C",
  plum: "#4A2C3D",
  like: "#D4553A",
  pass: "#6E6166",
  success: "#2E8B62",
  successSoft: "#E1F3EA",
  danger: "#C2412D",
  dangerSoft: "#FBE6E2",
  overlay: "rgba(36, 27, 31, 0.45)",
  scrim: "rgba(18, 12, 15, 0.72)"
};

export const dark: Palette = {
  background: "#151013",
  surface: "#1F181C",
  surfaceAlt: "#2A2126",
  surfaceRaised: "#2F252B",
  border: "#3A2F35",
  text: "#F6EEEA",
  textMuted: "#B9AAB0",
  textSubtle: "#85777D",
  primary: "#F0754F",
  primaryPressed: "#DA6440",
  primarySoft: "#3F2620",
  onPrimary: "#1A1013",
  accent: "#F2AE5B",
  plum: "#C9A2B8",
  like: "#F0754F",
  pass: "#B9AAB0",
  success: "#5BC293",
  successSoft: "#1D3329",
  danger: "#F07A66",
  dangerSoft: "#3B211D",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.78)"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 28, xxl: 40 } as const;
export const radii = { sm: 10, md: 16, lg: 24, xl: 32, pill: 999 } as const;

const displayFamily = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

export const typography = {
  display: { fontFamily: displayFamily, fontSize: 34, lineHeight: 40, fontWeight: "600" as const },
  title: { fontFamily: displayFamily, fontSize: 26, lineHeight: 32, fontWeight: "600" as const },
  heading: { fontSize: 19, lineHeight: 25, fontWeight: "700" as const },
  body: { fontSize: 16, lineHeight: 23, fontWeight: "400" as const },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" as const },
  caption: { fontSize: 12.5, lineHeight: 17, fontWeight: "500" as const }
};

export type TypographyVariant = keyof typeof typography;
