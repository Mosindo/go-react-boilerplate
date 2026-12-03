import React, { createContext, useContext, useMemo } from "react";
import { Platform, StyleSheet, useColorScheme } from "react-native";
import { darkPalette, fontSizes, lightPalette, radii, spacing, type Palette } from "./palette";

export type Theme = {
  dark: boolean;
  colors: Palette;
  spacing: typeof spacing;
  radii: typeof radii;
  fontSizes: typeof fontSizes;
  fonts: { display: string | undefined };
};

const displayFont = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

function buildTheme(dark: boolean): Theme {
  return {
    dark,
    colors: dark ? darkPalette : lightPalette,
    spacing,
    radii,
    fontSizes,
    fonts: { display: displayFont }
  };
}

const ThemeContext = createContext<Theme>(buildTheme(true));

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const scheme = useColorScheme();
  const theme = useMemo(() => buildTheme(scheme !== "light"), [scheme]);
  return <ThemeContext.Provider value={theme}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/**
 * Creates a memoised, theme-aware StyleSheet hook:
 *   const useStyles = makeStyles((t) => ({ root: { backgroundColor: t.colors.background } }));
 */
export function makeStyles<T extends StyleSheet.NamedStyles<T>>(factory: (theme: Theme) => T) {
  return function useStyles(): T {
    const theme = useTheme();
    return useMemo(() => StyleSheet.create(factory(theme)), [theme]);
  };
}
