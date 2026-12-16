import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme, type TypographyVariant } from "../theme";

type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "success" | "inverse" | "onPrimary";

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  tone?: Tone;
  align?: "left" | "center" | "right";
  serif?: boolean;
};

export function Text({ variant = "body", tone = "default", align, serif, style, ...props }: TextProps) {
  const { colors, typography } = useTheme();
  const toneColor: Record<Tone, string> = {
    default: colors.text,
    muted: colors.textMuted,
    subtle: colors.textSubtle,
    primary: colors.primary,
    danger: colors.danger,
    success: colors.success,
    inverse: "#FFFFFF",
    onPrimary: colors.onPrimary
  };
  return (
    <RNText
      style={[
        typography[variant],
        { color: toneColor[tone], textAlign: align },
        serif ? { fontFamily: SERIF_FAMILY } : null,
        variant === "overline" ? { textTransform: "uppercase" } : null,
        style
      ]}
      {...props}
    />
  );
}

/** Editorial serif used for titles and the wordmark. */
export const SERIF_FAMILY = "Georgia";
