import React from "react";
import { StyleSheet, Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme, type Theme } from "../theme";

export type TextVariant = "display" | "title" | "heading" | "body" | "label" | "caption";
export type TextTone = "default" | "muted" | "subtle" | "primary" | "accent" | "danger" | "onPrimary" | "onPhoto";

export type TextProps = RNTextProps & {
  variant?: TextVariant;
  tone?: TextTone;
  weight?: "regular" | "medium" | "semibold" | "bold";
  align?: "left" | "center" | "right";
};

const sizes: Record<TextVariant, { fontSize: number; lineHeight: number; letterSpacing?: number }> = {
  display: { fontSize: 34, lineHeight: 40, letterSpacing: -0.6 },
  title: { fontSize: 26, lineHeight: 32, letterSpacing: -0.4 },
  heading: { fontSize: 19, lineHeight: 25, letterSpacing: -0.2 },
  body: { fontSize: 16, lineHeight: 23 },
  label: { fontSize: 14, lineHeight: 19 },
  caption: { fontSize: 12, lineHeight: 16, letterSpacing: 0.1 }
};

function toneColor(theme: Theme, tone: TextTone): string {
  const c = theme.colors;
  switch (tone) {
    case "muted":
      return c.textMuted;
    case "subtle":
      return c.textSubtle;
    case "primary":
      return c.primary;
    case "accent":
      return c.accent;
    case "danger":
      return c.danger;
    case "onPrimary":
      return c.onPrimary;
    case "onPhoto":
      return c.onPhoto;
    default:
      return c.text;
  }
}

const weights = { regular: "400", medium: "500", semibold: "600", bold: "700" } as const;

export function Text({ variant = "body", tone = "default", weight, align, style, ...props }: TextProps) {
  const theme = useTheme();
  const isDisplay = variant === "display" || variant === "title";
  return (
    <RNText
      {...props}
      style={[
        sizes[variant],
        {
          color: toneColor(theme, tone),
          fontWeight: weights[weight ?? (isDisplay || variant === "heading" ? "bold" : "regular")],
          textAlign: align
        },
        isDisplay ? { fontFamily: theme.fonts.display } : null,
        styles.base,
        style
      ]}
    />
  );
}

const styles = StyleSheet.create({ base: {} });
