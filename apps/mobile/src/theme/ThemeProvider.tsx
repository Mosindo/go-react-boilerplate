import React, { createContext, useContext, useMemo } from "react";
import { useColorScheme } from "react-native";
import { dark, light, type Palette } from "./palette";

export type Theme = {
  scheme: "light" | "dark";
  colors: Palette;
};

const ThemeContext = createContext<Theme>({ scheme: "light", colors: light });

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const scheme = useColorScheme() === "dark" ? "dark" : "light";
  const value = useMemo<Theme>(() => ({ scheme, colors: scheme === "dark" ? dark : light }), [scheme]);
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/** Memoised theme-aware styles: `const styles = useStyles(makeStyles)`. */
export function useStyles<T>(factory: (colors: Palette) => T): T {
  const { colors } = useTheme();
  return useMemo(() => factory(colors), [colors, factory]);
}
