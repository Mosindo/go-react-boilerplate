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
  like: string;
  pass: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
  bubbleMine: string;
  onBubbleMine: string;
  bubbleTheirs: string;
};

// "Lueur": a warm ember glow on deep plum (dark) or warm paper (light).
export const darkPalette: Palette = {
  background: "#120D12",
  surface: "#1B151B",
  surfaceAlt: "#251D25",
  surfaceRaised: "#2E242E",
  border: "#3A2E39",
  text: "#F7EFE9",
  textMuted: "#BCAEB5",
  textSubtle: "#8D7F87",
  primary: "#FF7F5C",
  primaryPressed: "#E86C4A",
  primarySoft: "#3A221E",
  onPrimary: "#1E0F0B",
  accent: "#F3B86E",
  like: "#FF7F5C",
  pass: "#A99BA4",
  success: "#62C99E",
  successSoft: "#1C3329",
  danger: "#FF6170",
  dangerSoft: "#3A1A20",
  overlay: "rgba(10, 6, 10, 0.72)",
  scrim: "rgba(0, 0, 0, 0.55)",
  bubbleMine: "#FF7F5C",
  onBubbleMine: "#1E0F0B",
  bubbleTheirs: "#2E242E"
};

export const lightPalette: Palette = {
  background: "#FBF6F2",
  surface: "#FFFFFF",
  surfaceAlt: "#F4EBE5",
  surfaceRaised: "#FFFFFF",
  border: "#E9DDD5",
  text: "#24171F",
  textMuted: "#6C5B65",
  textSubtle: "#9A8A93",
  primary: "#D9573A",
  primaryPressed: "#BF4A30",
  primarySoft: "#FBE3DA",
  onPrimary: "#FFFFFF",
  accent: "#B7792F",
  like: "#D9573A",
  pass: "#8B7A84",
  success: "#2E8B62",
  successSoft: "#E1F4EA",
  danger: "#C9303F",
  dangerSoft: "#FBE4E6",
  overlay: "rgba(36, 23, 31, 0.55)",
  scrim: "rgba(0, 0, 0, 0.45)",
  bubbleMine: "#D9573A",
  onBubbleMine: "#FFFFFF",
  bubbleTheirs: "#F4EBE5"
};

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

export const fontSizes = {
  caption: 12,
  small: 14,
  body: 16,
  lead: 18,
  title: 24,
  display: 34
} as const;
