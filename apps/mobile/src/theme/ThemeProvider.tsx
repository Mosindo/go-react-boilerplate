import React, { createContext, useContext, useMemo } from "react";
import { StyleSheet, useColorScheme } from "react-native";
import { darkPalette, lightPalette, type Palette } from "./palette";

export type Theme = {
  dark: boolean;
  colors: Palette;
};

const ThemeContext = createContext<Theme>({ dark: false, colors: lightPalette });

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const scheme = useColorScheme();
  const value = useMemo<Theme>(
    () => ({ dark: scheme === "dark", colors: scheme === "dark" ? darkPalette : lightPalette }),
    [scheme]
  );
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/** Creates a memoised, theme-aware StyleSheet hook. */
export function makeStyles<T extends StyleSheet.NamedStyles<T>>(factory: (theme: Theme) => T) {
  return function useStyles(): T {
    const theme = useTheme();
    return useMemo(() => StyleSheet.create(factory(theme)), [theme]);
  };
}
