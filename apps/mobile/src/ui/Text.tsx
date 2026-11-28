import React from "react";
import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from "react-native";
import { colors, typography, type TypographyVariant } from "./theme";

export type TextTone = "default" | "muted" | "subtle" | "primary" | "accent" | "danger" | "success" | "onPrimary";

const toneColor: Record<TextTone, string> = {
  default: colors.text,
  muted: colors.textMuted,
  subtle: colors.textSubtle,
  primary: colors.primary,
  accent: colors.accent,
  danger: colors.danger,
  success: colors.success,
  onPrimary: colors.onPrimary
};

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  tone?: TextTone;
  align?: TextStyle["textAlign"];
};

export function Text({ variant = "body", tone = "default", align, style, ...props }: TextProps) {
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[typography[variant] as TextStyle, { color: toneColor[tone] }, align ? { textAlign: align } : null, style]}
      {...props}
    />
  );
}
