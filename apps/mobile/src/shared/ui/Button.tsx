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
import { Ionicons } from "@expo/vector-icons";
import { Text } from "./Text";
import { colors, layout, radii, shadows, spacing } from "./tokens";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";
type IconName = React.ComponentProps<typeof Ionicons>["name"];

export type ButtonProps = Omit<PressableProps, "style" | "children"> & {
  label: string;
  variant?: ButtonVariant;
  loading?: boolean;
  icon?: IconName;
  compact?: boolean;
  style?: StyleProp<ViewStyle>;
};

const palette: Record<ButtonVariant, { bg: string; fg: string; border: string }> = {
  primary: { bg: colors.primary, fg: colors.onPrimary, border: colors.primary },
  secondary: { bg: colors.surfaceMuted, fg: colors.text, border: colors.border },
  ghost: { bg: colors.transparent, fg: colors.textMuted, border: colors.transparent },
  danger: { bg: colors.dangerSoft, fg: colors.danger, border: colors.dangerBorder }
};

export function Button({ label, variant = "primary", loading, icon, compact, disabled, style, ...props }: ButtonProps) {
  const p = palette[variant];
  const isDisabled = disabled || loading;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: !!isDisabled, busy: !!loading }}
      disabled={isDisabled}
      style={({ pressed }) => [
        styles.base,
        compact ? styles.compact : null,
        { backgroundColor: p.bg, borderColor: p.border },
        variant === "primary" && !isDisabled ? shadows.glow : null,
        pressed ? styles.pressed : null,
        isDisabled ? styles.disabled : null,
        style
      ]}
      {...props}
    >
      <View style={styles.content}>
        {loading ? (
          <ActivityIndicator color={p.fg} size="small" />
        ) : icon ? (
          <Ionicons color={p.fg} name={icon} size={18} />
        ) : null}
        <Text style={{ color: p.fg }} variant="label">
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

export type IconButtonProps = Omit<PressableProps, "style" | "children"> & {
  icon: IconName;
  accessibilityLabel: string;
  size?: number;
  color?: string;
  background?: string;
  style?: StyleProp<ViewStyle>;
};

export function IconButton({
  icon,
  size = 22,
  color = colors.text,
  background = colors.surfaceMuted,
  style,
  ...props
}: IconButtonProps) {
  return (
    <Pressable
      accessibilityRole="button"
      hitSlop={8}
      style={({ pressed }) => [
        styles.icon,
        { backgroundColor: background, width: size + 24, height: size + 24 },
        pressed ? styles.pressed : null,
        props.disabled ? styles.disabled : null,
        style
      ]}
      {...props}
    >
      <Ionicons color={color} name={icon} size={size} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    minHeight: layout.touchTarget + 4,
    borderRadius: radii.pill,
    borderWidth: 1,
    paddingHorizontal: spacing.xl,
    alignItems: "center",
    justifyContent: "center"
  },
  compact: {
    minHeight: 40,
    paddingHorizontal: spacing.lg
  },
  content: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm
  },
  pressed: {
    opacity: 0.85,
    transform: [{ scale: 0.98 }]
  },
  disabled: {
    opacity: 0.5
  },
  icon: {
    borderRadius: radii.pill,
    alignItems: "center",
    justifyContent: "center"
  }
});
