import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { typography, useTheme, type TypographyVariant } from "../theme";

export type TextTone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "inverse";

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  tone?: TextTone;
  center?: boolean;
};

export function Text({ variant = "body", tone = "default", center, style, ...props }: TextProps) {
  const { colors } = useTheme();
  const color = {
    default: colors.text,
    muted: colors.textMuted,
    subtle: colors.textSubtle,
    primary: colors.primary,
    danger: colors.danger,
    success: colors.success,
    inverse: "#FFFFFF"
  }[tone];
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[typography[variant], { color }, center ? { textAlign: "center" } : null, style]}
      {...props}
    />
  );
}
