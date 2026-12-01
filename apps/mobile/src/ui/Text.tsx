import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import type { Palette, Theme } from "../theme/theme";

type Variant = keyof Theme["type"];

export type TextProps = RNTextProps & {
  variant?: Variant;
  color?: keyof Palette;
  align?: "left" | "center" | "right";
};

export function Text({ variant = "body", color = "text", align, style, ...props }: TextProps) {
  const theme = useTheme();
  return (
    <RNText
      {...props}
      style={[theme.type[variant], { color: theme.colors[color] }, align ? { textAlign: align } : null, style]}
    />
  );
}
