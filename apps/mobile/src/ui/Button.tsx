import React, { type ReactNode } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type PressableProps, type StyleProp, type ViewStyle } from "react-native";
import { Text, type TextTone } from "./Text";
import { colors, radii, spacing } from "./theme";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

type ButtonProps = Omit<PressableProps, "children" | "style"> & {
  label: string;
  variant?: ButtonVariant;
  loading?: boolean;
  icon?: ReactNode;
  compact?: boolean;
  style?: StyleProp<ViewStyle>;
};

const variantStyle: Record<ButtonVariant, ViewStyle> = {
  primary: { backgroundColor: colors.primary },
  secondary: { backgroundColor: colors.surfaceMuted, borderWidth: 1, borderColor: colors.border },
  ghost: { backgroundColor: "transparent" },
  danger: { backgroundColor: colors.dangerSoft, borderWidth: 1, borderColor: colors.danger }
};

const labelTone: Record<ButtonVariant, TextTone> = {
  primary: "onPrimary",
  secondary: "default",
  ghost: "primary",
  danger: "danger"
};

export function Button({ label, variant = "primary", loading = false, disabled, icon, compact, style, ...props }: ButtonProps) {
  const isDisabled = disabled || loading;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: !!isDisabled, busy: loading }}
      disabled={isDisabled}
      style={({ pressed }) => [
        styles.base,
        compact ? styles.compact : null,
        variantStyle[variant],
        pressed && variant === "primary" ? { backgroundColor: colors.primaryPressed } : null,
        pressed && variant !== "primary" ? styles.pressed : null,
        isDisabled ? styles.disabled : null,
        style
      ]}
      {...props}
    >
      <View style={styles.content}>
        {loading ? <ActivityIndicator size="small" color={variant === "primary" ? colors.onPrimary : colors.text} /> : icon}
        <Text variant="label" tone={labelTone[variant]} style={styles.label}>
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    minHeight: 52,
    borderRadius: radii.pill,
    paddingHorizontal: spacing.xl,
    alignItems: "center",
    justifyContent: "center"
  },
  compact: {
    minHeight: 40,
    paddingHorizontal: spacing.md
  },
  content: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.xs
  },
  label: {
    fontSize: 16
  },
  pressed: {
    opacity: 0.8
  },
  disabled: {
    opacity: 0.5
  }
});
