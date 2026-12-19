import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type PressableProps, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { radii, spacing, useTheme } from "../theme";
import { Text } from "./Text";

type Variant = "primary" | "secondary" | "ghost" | "danger" | "outline";

export type ButtonProps = Omit<PressableProps, "style" | "children"> & {
  label: string;
  variant?: Variant;
  loading?: boolean;
  icon?: keyof typeof Ionicons.glyphMap;
  size?: "md" | "lg";
  style?: ViewStyle;
};

export function Button({
  label,
  variant = "primary",
  loading,
  icon,
  size = "lg",
  disabled,
  style,
  ...props
}: ButtonProps) {
  const { colors } = useTheme();
  const isDisabled = disabled || loading;
  const palette: Record<Variant, { bg: string; fg: string; border?: string; pressed: string }> = {
    primary: { bg: colors.primary, fg: colors.onPrimary, pressed: colors.primaryPressed },
    secondary: { bg: colors.primarySoft, fg: colors.primary, pressed: colors.surfaceMuted },
    ghost: { bg: "transparent", fg: colors.primary, pressed: colors.surfaceMuted },
    danger: { bg: colors.danger, fg: "#FFFFFF", pressed: colors.danger },
    outline: { bg: "transparent", fg: colors.text, border: colors.border, pressed: colors.surfaceMuted }
  };
  const p = palette[variant];

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: !!isDisabled, busy: !!loading }}
      disabled={isDisabled}
      style={({ pressed }) => [
        styles.base,
        { minHeight: size === "lg" ? 54 : 44, backgroundColor: pressed ? p.pressed : p.bg },
        p.border ? { borderWidth: 1, borderColor: p.border } : null,
        isDisabled ? styles.disabled : null,
        style
      ]}
      {...props}
    >
      <View style={styles.row}>
        {loading ? <ActivityIndicator color={p.fg} /> : icon ? <Ionicons name={icon} size={19} color={p.fg} /> : null}
        <Text variant="label" style={{ color: p.fg, fontSize: size === "lg" ? 16 : 15 }}>
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    borderRadius: radii.pill,
    paddingHorizontal: spacing.xl,
    alignItems: "center",
    justifyContent: "center"
  },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  disabled: { opacity: 0.5 }
});
