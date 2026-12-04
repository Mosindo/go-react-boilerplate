import React from "react";
import { Text as RNText, type TextProps as RNTextProps } from "react-native";
import { useTheme, type TypographyVariant } from "../theme";

type Tone = "default" | "muted" | "subtle" | "primary" | "danger" | "inverse" | "success";

export type TextProps = RNTextProps & {
  variant?: TypographyVariant;
  tone?: Tone;
  weight?: "400" | "500" | "600" | "700";
  align?: "left" | "center" | "right";
};

export function Text({ variant = "body", tone = "default", weight, align, style, ...rest }: TextProps) {
  const { colors, typography } = useTheme();
  const color = {
    default: colors.text,
    muted: colors.textMuted,
    subtle: colors.textSubtle,
    primary: colors.primary,
    danger: colors.danger,
    inverse: colors.primaryText,
    success: colors.success
  }[tone];
  return (
    <RNText
      style={[
        typography[variant],
        { color },
        weight ? { fontWeight: weight } : null,
        align ? { textAlign: align } : null,
        style
      ]}
      {...rest}
    />
  );
}
