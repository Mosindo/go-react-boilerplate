import React from "react";
import { Text as RNText, type TextProps as RNTextProps, type TextStyle } from "react-native";
import { fontSizes, useTheme, type Palette } from "../theme";

export type TextVariant = "display" | "title" | "heading" | "lead" | "body" | "label" | "caption";
export type TextTone = "default" | "muted" | "subtle" | "primary" | "accent" | "danger" | "success" | "inverse" | "onPrimary";

export type TextProps = RNTextProps & {
  variant?: TextVariant;
  tone?: TextTone;
  weight?: "400" | "500" | "600" | "700" | "800";
  align?: TextStyle["textAlign"];
};

const variants: Record<TextVariant, TextStyle> = {
  display: { fontSize: fontSizes.display, lineHeight: 40, letterSpacing: -0.6, fontWeight: "700" },
  title: { fontSize: fontSizes.title, lineHeight: 30, letterSpacing: -0.4, fontWeight: "700" },
  heading: { fontSize: fontSizes.lead, lineHeight: 24, letterSpacing: -0.2, fontWeight: "600" },
  lead: { fontSize: fontSizes.lead, lineHeight: 26 },
  body: { fontSize: fontSizes.body, lineHeight: 23 },
  label: { fontSize: fontSizes.label, lineHeight: 18, fontWeight: "600", letterSpacing: 0.1 },
  caption: { fontSize: fontSizes.caption, lineHeight: 16 }
};

function toneColor(tone: TextTone, c: Palette): string {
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
    case "success":
      return c.success;
    case "inverse":
      return "#FFFFFF";
    case "onPrimary":
      return c.onPrimary;
    default:
      return c.text;
  }
}

export function Text({ variant = "body", tone = "default", weight, align, style, ...props }: TextProps) {
  const { colors, fonts } = useTheme();
  const isDisplay = variant === "display" || variant === "title";
  return (
    <RNText
      {...props}
      style={[
        variants[variant],
        { color: toneColor(tone, colors) },
        isDisplay && fonts.display ? { fontFamily: fonts.display } : null,
        weight ? { fontWeight: weight } : null,
        align ? { textAlign: align } : null,
        style
      ]}
    />
  );
}
