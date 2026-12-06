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
  onPrimary: string;
  primarySoft: string;
  accent: string;
  like: string;
  pass: string;
  success: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
};

// "Lueur" (glow): warm amber light on deep plum-ink, ivory text.
export const darkPalette: Palette = {
  background: "#120F15",
  surface: "#1B1720",
  surfaceAlt: "#25202B",
  surfaceRaised: "#2E2835",
  border: "#3A3342",
  text: "#F7F0EA",
  textMuted: "#B9AEB6",
  textSubtle: "#8B808A",
  primary: "#F2A65A",
  primaryPressed: "#E08F3F",
  onPrimary: "#1E1308",
  primarySoft: "rgba(242, 166, 90, 0.16)",
  accent: "#C9A7EB",
  like: "#F2A65A",
  pass: "#B9AEB6",
  success: "#7BD3A0",
  danger: "#FF7A7A",
  dangerSoft: "rgba(255, 122, 122, 0.14)",
  overlay: "rgba(8, 6, 10, 0.72)",
  scrim: "rgba(18, 15, 21, 0.92)"
};

export const lightPalette: Palette = {
  background: "#FBF7F3",
  surface: "#FFFFFF",
  surfaceAlt: "#F3ECE5",
  surfaceRaised: "#FFFFFF",
  border: "#E6DCD3",
  text: "#1E1720",
  textMuted: "#6C6170",
  textSubtle: "#978C96",
  primary: "#E8914A",
  primaryPressed: "#D37C35",
  onPrimary: "#1E1308",
  primarySoft: "rgba(232, 145, 74, 0.14)",
  accent: "#7E57C2",
  like: "#E8914A",
  pass: "#6C6170",
  success: "#1E8E5A",
  danger: "#D64545",
  dangerSoft: "rgba(214, 69, 69, 0.1)",
  overlay: "rgba(30, 23, 32, 0.55)",
  scrim: "rgba(251, 247, 243, 0.94)"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 28, xxl: 40 } as const;
export const radii = { sm: 10, md: 16, lg: 24, xl: 32, pill: 999 } as const;
export const fontSizes = { xs: 12, sm: 14, md: 16, lg: 19, xl: 24, xxl: 32, display: 40 } as const;
