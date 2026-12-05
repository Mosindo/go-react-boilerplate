import React from "react";
import {
  ActivityIndicator,
  Pressable,
  StyleSheet,
  View,
  type PressableProps,
  type StyleProp,
  type ViewStyle
} from "react-native";
import { colors, radii, spacing } from "../theme/tokens";
import { Text } from "./Text";

type Variant = "primary" | "secondary" | "ghost" | "danger";

export type ButtonProps = Omit<PressableProps, "style" | "children"> & {
  label: string;
  variant?: Variant;
  loading?: boolean;
  icon?: React.ReactNode;
  style?: StyleProp<ViewStyle>;
};

const backgrounds: Record<Variant, { idle: string; pressed: string; border: string }> = {
  primary: { idle: colors.accent, pressed: colors.accentPressed, border: colors.accent },
  secondary: { idle: colors.surfaceRaised, pressed: colors.surfacePressed, border: colors.border },
  ghost: { idle: "transparent", pressed: colors.surface, border: "transparent" },
  danger: { idle: colors.dangerSoft, pressed: colors.surfacePressed, border: colors.danger }
};

export function Button({ label, variant = "primary", loading, disabled, icon, style, ...props }: ButtonProps) {
  const palette = backgrounds[variant];
  const inactive = disabled || loading;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: !!inactive, busy: !!loading }}
      disabled={inactive}
      style={({ pressed }) => [
        styles.base,
        { backgroundColor: pressed ? palette.pressed : palette.idle, borderColor: palette.border },
        inactive ? styles.disabled : null,
        style
      ]}
      {...props}
    >
      <View style={styles.content}>
        {loading ? <ActivityIndicator color={variant === "primary" ? colors.accentText : colors.text} /> : icon}
        <Text variant="label" tone={variant === "primary" ? "inverse" : variant === "danger" ? "danger" : "default"}>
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
    borderWidth: 1,
    paddingHorizontal: spacing.xl,
    alignItems: "center",
    justifyContent: "center"
  },
  content: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  disabled: { opacity: 0.5 }
});
