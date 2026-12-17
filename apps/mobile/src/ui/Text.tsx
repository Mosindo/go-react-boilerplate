import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import type { TypeVariant } from "../theme/palette";

type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "onPrimary" | "inverse";

export type TextProps = RNTextProps & {
  variant?: TypeVariant;
  tone?: Tone;
  center?: boolean;
};

export function Text({ variant = "body", tone = "default", center, style, ...rest }: TextProps) {
  const { colors, type } = useTheme();
  const color = {
    default: colors.text,
    muted: colors.textMuted,
    subtle: colors.textSubtle,
    primary: colors.primary,
    danger: colors.danger,
    success: colors.success,
    onPrimary: colors.onPrimary,
    inverse: "#FFFFFF"
  }[tone];
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[type[variant], { color }, center && { textAlign: "center" }, variant === "overline" && { textTransform: "uppercase" }, style]}
      {...rest}
    />
  );
}
