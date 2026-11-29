import React from "react";
import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from "react-native";
import { useTheme, type Theme } from "../theme";

type Variant = keyof Theme["typography"];
type Tone = "default" | "muted" | "subtle" | "accent" | "onAccent" | "danger" | "success" | "gold";

export type TextProps = RNTextProps & {
  variant?: Variant;
  tone?: Tone;
  align?: TextStyle["textAlign"];
  weight?: TextStyle["fontWeight"];
};

export function Text({ variant = "body", tone = "default", align, weight, style, ...props }: TextProps) {
  const theme = useTheme();
  const colors: Record<Tone, string> = {
    default: theme.colors.text,
    muted: theme.colors.textMuted,
    subtle: theme.colors.textSubtle,
    accent: theme.colors.accent,
    onAccent: theme.colors.textOnAccent,
    danger: theme.colors.danger,
    success: theme.colors.success,
    gold: theme.colors.gold
  };
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[
        theme.typography[variant],
        { color: colors[tone] },
        align ? { textAlign: align } : null,
        weight ? { fontWeight: weight } : null,
        style
      ]}
      {...props}
    />
  );
}
