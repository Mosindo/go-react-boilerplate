import React from "react";
import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import type { TypographyVariant } from "../theme/tokens";

export type TextTone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "inverse";

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  tone?: TextTone;
  align?: TextStyle["textAlign"];
  weight?: TextStyle["fontWeight"];
};

export function Text({ variant = "body", tone = "default", align, weight, style, ...rest }: TextProps) {
  const t = useTheme();
  const color = {
    default: t.colors.text,
    muted: t.colors.textMuted,
    subtle: t.colors.textSubtle,
    primary: t.colors.primary,
    danger: t.colors.danger,
    success: t.colors.success,
    inverse: t.colors.onPrimary
  }[tone];
  const base = t.typography[variant];
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[
        base,
        { color },
        variant === "overline" ? { textTransform: "uppercase" } : null,
        align ? { textAlign: align } : null,
        weight ? { fontWeight: weight } : null,
        style
      ]}
      {...rest}
    />
  );
}
