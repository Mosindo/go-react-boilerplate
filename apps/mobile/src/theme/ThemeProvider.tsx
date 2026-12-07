import React, { createContext, useContext, useMemo } from "react";
import { Platform, StyleSheet, useColorScheme } from "react-native";
import { dark, light, radii, spacing, type Palette } from "./palette";

export type Theme = {
  scheme: "light" | "dark";
  colors: Palette;
  spacing: typeof spacing;
  radii: typeof radii;
  fonts: { display: string | undefined; body: string | undefined };
};

const displayFont = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

function buildTheme(scheme: "light" | "dark"): Theme {
  return {
    scheme,
    colors: scheme === "dark" ? dark : light,
    spacing,
    radii,
    fonts: { display: displayFont, body: undefined }
  };
}

const ThemeContext = createContext<Theme>(buildTheme("light"));

/** Follows the system appearance (light / dark). */
export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const system = useColorScheme();
  const theme = useMemo(() => buildTheme(system === "dark" ? "dark" : "light"), [system]);
  return <ThemeContext.Provider value={theme}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/** Memoized, theme-aware StyleSheet factory. */
export function makeStyles<T extends StyleSheet.NamedStyles<T>>(factory: (theme: Theme) => T): () => T {
  return function useStyles() {
    const theme = useTheme();
    return useMemo(() => StyleSheet.create(factory(theme)), [theme]);
  };
}
