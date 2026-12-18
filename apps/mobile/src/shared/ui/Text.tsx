import React from "react";
import { StyleSheet, Text as RNText, type TextProps as RNTextProps } from "react-native";
import { colors, typography } from "./tokens";

export type TextVariant = keyof typeof typography;
export type TextTone = "default" | "muted" | "subtle" | "primary" | "accent" | "danger" | "success" | "onPrimary";

export type TextProps = RNTextProps & {
  variant?: TextVariant;
  tone?: TextTone;
  center?: boolean;
};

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

export function Text({ variant = "body", tone = "default", center, style, ...props }: TextProps) {
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[typography[variant], { color: toneColor[tone] }, center ? styles.center : null, style]}
      {...props}
    />
  );
}

const styles = StyleSheet.create({
  center: { textAlign: "center" }
});
