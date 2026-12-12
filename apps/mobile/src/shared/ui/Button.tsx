import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type PressableProps, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../../theme";
import { Text, type TextTone } from "./Text";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

export type ButtonProps = Omit<PressableProps, "style" | "children"> & {
  label: string;
  variant?: ButtonVariant;
  loading?: boolean;
  fullWidth?: boolean;
  compact?: boolean;
  style?: StyleProp<ViewStyle>;
};

export function Button({
  label,
  variant = "primary",
  loading = false,
  disabled,
  fullWidth = false,
  compact = false,
  style,
  ...props
}: ButtonProps) {
  const { colors, radii, spacing } = useTheme();
  const isDisabled = disabled || loading;

  const palette: Record<ButtonVariant, { bg: string; border: string; tone: TextTone; spinner: string }> = {
    primary: { bg: colors.accent, border: colors.accent, tone: "onAccent", spinner: colors.onAccent },
    secondary: { bg: colors.surface, border: colors.border, tone: "default", spinner: colors.text },
    ghost: { bg: "transparent", border: "transparent", tone: "accent", spinner: colors.accentText },
    danger: { bg: colors.dangerSoft, border: colors.dangerSoft, tone: "danger", spinner: colors.danger }
  };
  const current = palette[variant];

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={props.accessibilityLabel ?? label}
      accessibilityState={{ disabled: !!isDisabled, busy: loading }}
      disabled={isDisabled}
      style={({ pressed }) => [
        styles.base,
        {
          backgroundColor: current.bg,
          borderColor: current.border,
          borderRadius: radii.pill,
          minHeight: compact ? 40 : 52,
          paddingHorizontal: compact ? spacing.md : spacing.xl
        },
        fullWidth ? styles.fullWidth : null,
        isDisabled ? styles.disabled : null,
        pressed ? styles.pressed : null,
        style
      ]}
      {...props}
    >
      <View style={styles.content}>
        {loading ? <ActivityIndicator color={current.spinner} size="small" /> : null}
        <Text variant="label" tone={current.tone}>
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1
  },
  fullWidth: { alignSelf: "stretch" },
  disabled: { opacity: 0.5 },
  pressed: { opacity: 0.85, transform: [{ scale: 0.98 }] },
  content: { flexDirection: "row", alignItems: "center", gap: 8 }
});
