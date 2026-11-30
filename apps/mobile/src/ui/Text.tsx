import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme, type TypeVariant } from "../theme";

type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "inverse";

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
    inverse: "#FFFFFF"
  }[tone];
  const accessibilityRole = variant === "display" || variant === "title" || variant === "heading" ? "header" : undefined;
  return (
    <RNText
      accessibilityRole={accessibilityRole}
      maxFontSizeMultiplier={1.6}
      style={[type[variant], { color }, center ? { textAlign: "center" } : null, style]}
      {...rest}
    />
  );
}
