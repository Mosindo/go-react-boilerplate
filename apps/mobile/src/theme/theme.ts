import { Platform, type TextStyle } from "react-native";
import { darkPalette, lightPalette, type Palette } from "./palette";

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

const displayFamily = Platform.select({
  ios: "Georgia",
  android: "serif",
  default: "Georgia, 'Times New Roman', serif"
});

type TypeScale = Record<
  "display" | "title" | "heading" | "subheading" | "body" | "bodyStrong" | "label" | "caption" | "button",
  TextStyle
>;

const typography: TypeScale = {
  display: { fontFamily: displayFamily, fontSize: 38, lineHeight: 44, letterSpacing: -0.5, fontWeight: "700" },
  title: { fontFamily: displayFamily, fontSize: 28, lineHeight: 34, letterSpacing: -0.3, fontWeight: "700" },
  heading: { fontSize: 20, lineHeight: 26, fontWeight: "700", letterSpacing: -0.2 },
  subheading: { fontSize: 17, lineHeight: 23, fontWeight: "600" },
  body: { fontSize: 16, lineHeight: 23 },
  bodyStrong: { fontSize: 16, lineHeight: 23, fontWeight: "600" },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "600" },
  caption: { fontSize: 13, lineHeight: 18 },
  button: { fontSize: 16, lineHeight: 20, fontWeight: "700", letterSpacing: 0.1 }
};

export type Theme = {
  dark: boolean;
  colors: Palette;
  spacing: typeof spacing;
  radii: typeof radii;
  typography: TypeScale;
  shadow: {
    card: object;
    floating: object;
  };
};

function buildTheme(colors: Palette, dark: boolean): Theme {
  return {
    dark,
    colors,
    spacing,
    radii,
    typography,
    shadow: {
      card: {
        shadowColor: colors.shadow,
        shadowOpacity: dark ? 0.4 : 0.08,
        shadowRadius: 18,
        shadowOffset: { width: 0, height: 8 },
        elevation: 3
      },
      floating: {
        shadowColor: colors.shadow,
        shadowOpacity: dark ? 0.55 : 0.16,
        shadowRadius: 26,
        shadowOffset: { width: 0, height: 14 },
        elevation: 8
      }
    }
  };
}

export const lightTheme = buildTheme(lightPalette, false);
export const darkTheme = buildTheme(darkPalette, true);
