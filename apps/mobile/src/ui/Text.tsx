import React from "react";
import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from "react-native";
import { fontSizes, useTheme } from "../theme";

type Variant = "display" | "title" | "heading" | "body" | "label" | "caption";
type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "onPrimary" | "inverse";

const variants: Record<Variant, TextStyle> = {
  display: { fontSize: fontSizes.display, lineHeight: 46, fontWeight: "800", letterSpacing: -1.2 },
  title: { fontSize: fontSizes.xxl, lineHeight: 38, fontWeight: "800", letterSpacing: -0.8 },
  heading: { fontSize: fontSizes.lg, lineHeight: 26, fontWeight: "700", letterSpacing: -0.3 },
  body: { fontSize: fontSizes.md, lineHeight: 23 },
  label: { fontSize: fontSizes.sm, lineHeight: 19, fontWeight: "600" },
  caption: { fontSize: fontSizes.xs, lineHeight: 16 }
};

export type TextProps = RNTextProps & { variant?: Variant; tone?: Tone; weight?: TextStyle["fontWeight"]; center?: boolean };

export function Text({ variant = "body", tone = "default", weight, center, style, ...props }: TextProps) {
  const { colors } = useTheme();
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
      style={[
        variants[variant],
        { color },
        weight ? { fontWeight: weight } : null,
        center ? { textAlign: "center" } : null,
        style
      ]}
      {...props}
    />
  );
}
