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
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
  like: string;
  pass: string;
};

/** "Lueur" light theme: warm ivory, ink and a terracotta ember accent. */
export const light: Palette = {
  background: "#FAF6F2",
  surface: "#FFFFFF",
  surfaceAlt: "#F3ECE6",
  surfaceRaised: "#FFFFFF",
  text: "#221A1D",
  textMuted: "#6F6266",
  textSubtle: "#9A8C90",
  border: "#E8DED7",
  borderStrong: "#D5C7BE",
  primary: "#C2513A",
  primaryPressed: "#A8432F",
  primarySoft: "#F6E1DA",
  onPrimary: "#FFFFFF",
  accent: "#2F5D62",
  accentSoft: "#DCE9E8",
  success: "#3F7D58",
  successSoft: "#E1F0E6",
  danger: "#B42318",
  dangerSoft: "#FBE4E1",
  overlay: "rgba(34, 26, 29, 0.45)",
  scrim: "rgba(20, 14, 16, 0.72)",
  like: "#C2513A",
  pass: "#2F5D62"
};

export const dark: Palette = {
  background: "#141012",
  surface: "#1E181B",
  surfaceAlt: "#2A2226",
  surfaceRaised: "#251E21",
  text: "#F4ECE8",
  textMuted: "#B3A4A8",
  textSubtle: "#85777B",
  border: "#3A3034",
  borderStrong: "#4D4146",
  primary: "#E77A5E",
  primaryPressed: "#D3684D",
  primarySoft: "#3A231E",
  onPrimary: "#1A1012",
  accent: "#7FB3B0",
  accentSoft: "#1F3334",
  success: "#7CC197",
  successSoft: "#1C2E23",
  danger: "#F97066",
  dangerSoft: "#3B1B19",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.75)",
  like: "#E77A5E",
  pass: "#7FB3B0"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 24, xxl: 32, xxxl: 48 } as const;

export const radii = { sm: 10, md: 14, lg: 20, xl: 28, pill: 999 } as const;

export const fontSizes = { caption: 12, label: 13, body: 16, lead: 18, title: 24, display: 34 } as const;
