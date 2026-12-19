export type Palette = {
  background: string;
  surface: string;
  surfaceMuted: string;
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
  accentSoft: string;
  like: string;
  pass: string;
  success: string;
  danger: string;
  dangerSoft: string;
  overlay: string;
  scrim: string;
};

// Original "Lueur" identity: deep plum + warm apricot on an ivory or ink base.
export const lightPalette: Palette = {
  background: "#FBF7F4",
  surface: "#FFFFFF",
  surfaceMuted: "#F4EDE8",
  surfaceRaised: "#FFFFFF",
  border: "#E9DFD8",
  text: "#221A1E",
  textMuted: "#6F6268",
  textSubtle: "#9C8F95",
  primary: "#8E3B65",
  primaryPressed: "#742E52",
  primarySoft: "#F5E6EE",
  onPrimary: "#FFFFFF",
  accent: "#E8893A",
  accentSoft: "#FCEBDC",
  like: "#8E3B65",
  pass: "#6F6268",
  success: "#2F7D5B",
  danger: "#C2362F",
  dangerSoft: "#FBE9E7",
  overlay: "rgba(34, 26, 30, 0.55)",
  scrim: "rgba(18, 12, 15, 0.72)"
};

export const darkPalette: Palette = {
  background: "#141013",
  surface: "#1D171B",
  surfaceMuted: "#271F24",
  surfaceRaised: "#2A2227",
  border: "#3A3036",
  text: "#F6EEF2",
  textMuted: "#B9ABB2",
  textSubtle: "#8C7E85",
  primary: "#E58BB6",
  primaryPressed: "#D06F9E",
  primarySoft: "#3A2330",
  onPrimary: "#2A0F1D",
  accent: "#F4AE6B",
  accentSoft: "#3A2A1C",
  like: "#E58BB6",
  pass: "#B9ABB2",
  success: "#6CC59C",
  danger: "#F07D73",
  dangerSoft: "#3B1F1D",
  overlay: "rgba(0, 0, 0, 0.6)",
  scrim: "rgba(0, 0, 0, 0.78)"
};
