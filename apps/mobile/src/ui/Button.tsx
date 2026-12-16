import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type PressableProps, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Variant = "primary" | "secondary" | "ghost" | "danger";

export type ButtonProps = Omit<PressableProps, "style" | "children"> & {
  label: string;
  variant?: Variant;
  loading?: boolean;
  icon?: keyof typeof Ionicons.glyphMap;
  size?: "md" | "lg";
  style?: StyleProp<ViewStyle>;
};

export function Button({ label, variant = "primary", loading, disabled, icon, size = "lg", style, ...props }: ButtonProps) {
  const { colors, radii, spacing } = useTheme();
  const isDisabled = disabled || loading;
  const palette: Record<Variant, { bg: string; fg: string; border: string; pressed: string }> = {
    primary: { bg: colors.primary, fg: colors.onPrimary, border: colors.primary, pressed: colors.primaryPressed },
    secondary: { bg: colors.surface, fg: colors.text, border: colors.border, pressed: colors.surfaceMuted },
    ghost: { bg: "transparent", fg: colors.primary, border: "transparent", pressed: colors.primarySoft },
    danger: { bg: colors.dangerSoft, fg: colors.danger, border: colors.dangerSoft, pressed: colors.dangerSoft }
  };
  const p = palette[variant];
  const textTone = variant === "primary" ? "onPrimary" : variant === "danger" ? "danger" : variant === "ghost" ? "primary" : "default";

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: !!isDisabled, busy: !!loading }}
      disabled={isDisabled}
      style={({ pressed }) => [
        styles.base,
        {
          minHeight: size === "lg" ? 54 : 44,
          paddingHorizontal: size === "lg" ? spacing.lg : spacing.md,
          borderRadius: radii.pill,
          backgroundColor: pressed ? p.pressed : p.bg,
          borderColor: p.border,
          opacity: isDisabled ? 0.55 : 1
        },
        style
      ]}
      {...props}
    >
      <View style={styles.row}>
        {loading ? <ActivityIndicator color={p.fg} size="small" /> : icon ? <Ionicons color={p.fg} name={icon} size={18} /> : null}
        <Text tone={textTone} variant="label" style={{ fontSize: size === "lg" ? 16 : 14 }}>
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: "center", justifyContent: "center", borderWidth: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 8 }
});
