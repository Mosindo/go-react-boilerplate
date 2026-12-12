import { useMemo } from "react";
import { useColorScheme } from "react-native";
import { darkColors, lightColors, radii, spacing, typography, type Theme } from "./tokens";

export * from "./tokens";

export function useTheme(): Theme {
  const scheme = useColorScheme();
  return useMemo(() => {
    const dark = scheme === "dark";
    return { dark, colors: dark ? darkColors : lightColors, spacing, radii, typography };
  }, [scheme]);
}

/** Builds a memoized style object from the current theme. */
export function useThemedStyles<T>(factory: (theme: Theme) => T): T {
  const theme = useTheme();
  return useMemo(() => factory(theme), [factory, theme]);
}
