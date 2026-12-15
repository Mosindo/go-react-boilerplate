import React from "react";
import { Text as RNText, type TextProps } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import type { Palette, TypographyVariant } from "../theme/tokens";

type Props = TextProps & {
  variant?: TypographyVariant;
  color?: keyof Palette;
  align?: "left" | "center" | "right";
};

export function Text({ variant = "body", color = "text", align, style, ...rest }: Props) {
  const theme = useTheme();
  return (
    <RNText
      {...rest}
      style={[theme.typography[variant], { color: theme.colors[color] }, align ? { textAlign: align } : null, style]}
    />
  );
}
