import React from "react";
import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from "react-native";
import { useTheme } from "../theme/ThemeProvider";

type Variant = "display" | "title" | "heading" | "body" | "label" | "caption";
type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "inverse" | "onPrimary";

export type TextProps = RNTextProps & { variant?: Variant; tone?: Tone; weight?: "400" | "500" | "600" | "700"; center?: boolean };

const sizes: Record<Variant, TextStyle> = {
  display: { fontSize: 34, lineHeight: 40, letterSpacing: -0.5 },
  title: { fontSize: 26, lineHeight: 32, letterSpacing: -0.3 },
  heading: { fontSize: 19, lineHeight: 25, fontWeight: "600" },
  body: { fontSize: 16, lineHeight: 23 },
  label: { fontSize: 14, lineHeight: 19, fontWeight: "500" },
  caption: { fontSize: 12.5, lineHeight: 17 }
};

export function Text({ variant = "body", tone = "default", weight, center, style, ...rest }: TextProps) {
  const { colors, fonts } = useTheme();
  const color = {
    default: colors.text,
    muted: colors.textMuted,
    subtle: colors.textSubtle,
    primary: colors.primary,
    danger: colors.danger,
    success: colors.success,
    inverse: "#FFFFFF",
    onPrimary: colors.onPrimary
  }[tone];
  const family = variant === "display" || variant === "title" ? fonts.display : fonts.body;
  return (
    <RNText
      maxFontSizeMultiplier={1.6}
      style={[
        sizes[variant],
        { color, fontFamily: family },
        weight ? { fontWeight: weight } : null,
        center ? { textAlign: "center" } : null,
        style
      ]}
      {...rest}
    />
  );
}
