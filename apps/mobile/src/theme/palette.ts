// "Hearth" visual identity: warm ember accent on cream (light) or deep plum-ink
// (dark), with a serif display face for warmth and a system sans for reading.
export type Palette = {
  background: string;
  surface: string;
  surfaceMuted: string;
  surfaceRaised: string;
  border: string;
  borderStrong: string;
  text: string;
  textMuted: string;
  textSubtle: string;
  textOnAccent: string;
  accent: string;
  accentPressed: string;
  accentSoft: string;
  gold: string;
  goldSoft: string;
  like: string;
  pass: string;
  success: string;
  successSoft: string;
  danger: string;
  dangerSoft: string;
  warning: string;
  overlay: string;
  scrim: string;
  shadow: string;
};

export const lightPalette: Palette = {
  background: "#FBF7F2",
  surface: "#FFFFFF",
  surfaceMuted: "#F4EDE5",
  surfaceRaised: "#FFFFFF",
  border: "#EADFD3",
  borderStrong: "#D6C6B6",
  text: "#24181B",
  textMuted: "#6F5F61",
  textSubtle: "#9A8A8A",
  textOnAccent: "#FFFFFF",
  accent: "#D4553A",
  accentPressed: "#B9442C",
  accentSoft: "#FBE4DA",
  gold: "#C6923A",
  goldSoft: "#F7EBD3",
  like: "#D4553A",
  pass: "#3B2F33",
  success: "#2F7D57",
  successSoft: "#E1F2E8",
  danger: "#B83A3A",
  dangerSoft: "#F8E1E0",
  warning: "#A86B12",
  overlay: "rgba(36, 24, 27, 0.55)",
  scrim: "rgba(20, 12, 14, 0.92)",
  shadow: "#3A2418"
};

export const darkPalette: Palette = {
  background: "#151012",
  surface: "#1F181B",
  surfaceMuted: "#2A2124",
  surfaceRaised: "#2E2428",
  border: "#3A2E32",
  borderStrong: "#54444A",
  text: "#F7EEE8",
  textMuted: "#BCAEA9",
  textSubtle: "#8C7E7C",
  textOnAccent: "#FFFFFF",
  accent: "#EE7052",
  accentPressed: "#D85E41",
  accentSoft: "#3B231E",
  gold: "#E2B15B",
  goldSoft: "#3A2E1C",
  like: "#EE7052",
  pass: "#F7EEE8",
  success: "#5DBB8A",
  successSoft: "#1D3328",
  danger: "#EF7A7A",
  dangerSoft: "#3A1F21",
  warning: "#E0A84A",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.9)",
  shadow: "#000000"
};
