import React, { createContext, useContext, useMemo } from "react";
import { Platform, useColorScheme } from "react-native";
import { darkPalette, lightPalette, radii, spacing, type Palette } from "./palette";

export type Theme = {
  dark: boolean;
  colors: Palette;
  spacing: typeof spacing;
  radii: typeof radii;
  fonts: {
    display: string | undefined;
  };
};

const displayFont = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, 'Times New Roman', serif" });

function buildTheme(dark: boolean): Theme {
  return { dark, colors: dark ? darkPalette : lightPalette, spacing, radii, fonts: { display: displayFont } };
}

const ThemeContext = createContext<Theme>(buildTheme(false));

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const scheme = useColorScheme();
  const theme = useMemo(() => buildTheme(scheme === "dark"), [scheme]);
  return <ThemeContext.Provider value={theme}>{children}</ThemeContext.Provider>;
}

export function useTheme(): Theme {
  return useContext(ThemeContext);
}

/** Memoized style factory bound to the current theme. */
export function useStyles<T>(factory: (theme: Theme) => T): T {
  const theme = useTheme();
  return useMemo(() => factory(theme), [factory, theme]);
}
