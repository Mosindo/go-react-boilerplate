import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme, type ColorTokens, type TypographyVariant } from "../../theme";

export type TextTone = "default" | "muted" | "subtle" | "accent" | "danger" | "success" | "onAccent";

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  tone?: TextTone;
  align?: "left" | "center" | "right";
};

const toneColor: Record<TextTone, keyof ColorTokens> = {
  default: "text",
  muted: "textMuted",
  subtle: "textSubtle",
  accent: "accentText",
  danger: "danger",
  success: "success",
  onAccent: "onAccent"
};

export function Text({ variant = "body", tone = "default", align, style, ...props }: TextProps) {
  const theme = useTheme();
  return (
    <RNText
      style={[theme.typography[variant], { color: theme.colors[toneColor[tone]] }, align ? { textAlign: align } : null, style]}
      {...props}
    />
  );
}
