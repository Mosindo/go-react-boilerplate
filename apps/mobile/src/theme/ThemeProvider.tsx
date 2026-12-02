import React, { createContext, useContext, useMemo, type ReactNode } from "react";
import { Platform, useColorScheme } from "react-native";
import { dark, light, type Palette } from "./palette";

export type Theme = {
  scheme: "light" | "dark";
  colors: Palette;
  fonts: { display: string | undefined };
};

const displayFont = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

const ThemeContext = createContext<Theme>({ scheme: "light", colors: light, fonts: { display: displayFont } });

/** Follows the OS appearance (light / dark). */
export function ThemeProvider({ children }: { children: ReactNode }) {
  const scheme = useColorScheme() === "dark" ? "dark" : "light";
  const value = useMemo<Theme>(() => ({ scheme, colors: scheme === "dark" ? dark : light, fonts: { display: displayFont } }), [scheme]);
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/** Builds a memoized style object from the active theme. */
export function useThemedStyles<T>(factory: (theme: Theme) => T): T {
  const theme = useTheme();
  return useMemo(() => factory(theme), [factory, theme]);
}
