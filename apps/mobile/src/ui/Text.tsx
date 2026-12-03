import React from "react";
import { Text, type TextProps, type TextStyle } from "react-native";
import { useTheme } from "../theme/ThemeProvider";

type Variant = "display" | "title" | "heading" | "lead" | "body" | "label" | "caption";
type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "inverse";

export type AppTextProps = TextProps & { variant?: Variant; tone?: Tone; align?: TextStyle["textAlign"] };

export function AppText({ variant = "body", tone = "default", align, style, ...rest }: AppTextProps) {
  const t = useTheme();
  const colors: Record<Tone, string> = {
    default: t.colors.text,
    muted: t.colors.textMuted,
    subtle: t.colors.textSubtle,
    primary: t.colors.primary,
    danger: t.colors.danger,
    success: t.colors.success,
    inverse: "#FFFFFF"
  };
  const variants: Record<Variant, TextStyle> = {
    display: {
      fontFamily: t.fonts.display,
      fontSize: t.fontSizes.display,
      lineHeight: 40,
      fontWeight: "700",
      letterSpacing: -0.5
    },
    title: {
      fontFamily: t.fonts.display,
      fontSize: t.fontSizes.title,
      lineHeight: 30,
      fontWeight: "700",
      letterSpacing: -0.3
    },
    heading: { fontSize: t.fontSizes.lead, lineHeight: 24, fontWeight: "700" },
    lead: { fontSize: t.fontSizes.lead, lineHeight: 26 },
    body: { fontSize: t.fontSizes.body, lineHeight: 23 },
    label: { fontSize: t.fontSizes.small, lineHeight: 18, fontWeight: "600" },
    caption: { fontSize: t.fontSizes.caption, lineHeight: 16 }
  };
  return (
    <Text
      accessibilityRole={variant === "display" || variant === "title" ? "header" : undefined}
      style={[variants[variant], { color: colors[tone], textAlign: align }, style]}
      {...rest}
    />
  );
}
