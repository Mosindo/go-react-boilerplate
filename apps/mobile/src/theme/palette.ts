export type Palette = {
  background: string;
  surface: string;
  surfaceAlt: string;
  border: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  primary: string;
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

/** Warm, adult palette: terracotta on deep cocoa (dark) or warm paper (light). */
export const light: Palette = {
  background: "#FAF6F2",
  surface: "#FFFFFF",
  surfaceAlt: "#F2EBE5",
  border: "#E6DCD4",
  text: "#231A16",
  textMuted: "#6E625B",
  textSubtle: "#978A82",
  primary: "#B4502F",
  onPrimary: "#FFFFFF",
  primarySoft: "#F6E2DA",
  accent: "#B07A2A",
  like: "#B4502F",
  pass: "#6E625B",
  success: "#2F7D5B",
  danger: "#B42318",
  dangerSoft: "#FDECEA",
  overlay: "rgba(35, 26, 22, 0.45)",
  scrim: "rgba(18, 12, 10, 0.78)"
};

export const dark: Palette = {
  background: "#141110",
  surface: "#1E1A18",
  surfaceAlt: "#29231F",
  border: "#3A322D",
  text: "#F6EFE9",
  textMuted: "#BBAFA7",
  textSubtle: "#8C8078",
  primary: "#EE8A6A",
  onPrimary: "#1C100C",
  primarySoft: "#3A2520",
  accent: "#E2B26A",
  like: "#EE8A6A",
  pass: "#BBAFA7",
  success: "#6CC49B",
  danger: "#F28B82",
  dangerSoft: "#3B1F1D",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(10, 7, 6, 0.82)"
};

export const spacing = { xxs: 4, xs: 8, sm: 12, md: 16, lg: 20, xl: 28, xxl: 40 } as const;
export const radii = { sm: 10, md: 16, lg: 24, xl: 32, pill: 999 } as const;
