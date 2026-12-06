import React, { createContext, useContext, useMemo } from "react";
import { useColorScheme } from "react-native";
import { darkPalette, lightPalette, type Palette } from "./palette";

type Theme = { colors: Palette; dark: boolean };

const ThemeContext = createContext<Theme>({ colors: darkPalette, dark: true });

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const scheme = useColorScheme();
  const value = useMemo<Theme>(() => {
    const dark = scheme !== "light";
    return { colors: dark ? darkPalette : lightPalette, dark };
  }, [scheme]);
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/** Builds memoized styles from the active palette. */
export function makeStyles<T>(factory: (colors: Palette) => T): () => T {
  const cache = new WeakMap<Palette, T>();
  return function useStyles() {
    const { colors } = useTheme();
    let styles = cache.get(colors);
    if (!styles) {
      styles = factory(colors);
      cache.set(colors, styles);
    }
    return styles;
  };
}
