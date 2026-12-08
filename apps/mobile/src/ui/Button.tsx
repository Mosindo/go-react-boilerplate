import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

type ButtonProps = {
  label: string;
  onPress?: () => void;
  variant?: ButtonVariant;
  loading?: boolean;
  disabled?: boolean;
  icon?: keyof typeof Ionicons.glyphMap;
  size?: "md" | "sm";
  style?: StyleProp<ViewStyle>;
  testID?: string;
  accessibilityHint?: string;
};

export function Button({
  label,
  onPress,
  variant = "primary",
  loading = false,
  disabled = false,
  icon,
  size = "md",
  style,
  testID,
  accessibilityHint
}: ButtonProps) {
  const t = useTheme();
  const inactive = disabled || loading;
  const palette = {
    primary: { bg: t.colors.primary, pressed: t.colors.primaryPressed, fg: t.colors.onPrimary, border: t.colors.primary },
    secondary: { bg: t.colors.surface, pressed: t.colors.surfaceMuted, fg: t.colors.text, border: t.colors.borderStrong },
    ghost: { bg: "transparent", pressed: t.colors.surfaceMuted, fg: t.colors.primary, border: "transparent" },
    danger: { bg: t.colors.dangerSoft, pressed: t.colors.dangerSoft, fg: t.colors.danger, border: t.colors.dangerSoft }
  }[variant];

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityHint={accessibilityHint}
      accessibilityState={{ disabled: inactive, busy: loading }}
      disabled={inactive}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.base,
        {
          minHeight: size === "md" ? 52 : 40,
          paddingHorizontal: size === "md" ? t.spacing.xl : t.spacing.md,
          borderRadius: t.radii.pill,
          backgroundColor: pressed ? palette.pressed : palette.bg,
          borderColor: palette.border,
          opacity: inactive && !loading ? 0.5 : 1,
          transform: [{ scale: pressed ? 0.98 : 1 }]
        },
        style
      ]}
    >
      <View style={styles.row}>
        {loading ? (
          <ActivityIndicator color={palette.fg} />
        ) : (
          <>
            {icon ? <Ionicons name={icon} size={size === "md" ? 20 : 16} color={palette.fg} /> : null}
            <Text variant="label" style={{ color: palette.fg, fontSize: size === "md" ? 16 : 14 }}>
              {label}
            </Text>
          </>
        )}
      </View>
    </Pressable>
  );
}

type IconButtonProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress?: () => void;
  size?: number;
  color?: string;
  background?: string;
  disabled?: boolean;
  testID?: string;
  style?: StyleProp<ViewStyle>;
};

export function IconButton({ icon, label, onPress, size = 44, color, background, disabled, testID, style }: IconButtonProps) {
  const t = useTheme();
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      hitSlop={8}
      disabled={disabled}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          alignItems: "center",
          justifyContent: "center",
          backgroundColor: background ?? "transparent",
          opacity: disabled ? 0.4 : pressed ? 0.7 : 1,
          transform: [{ scale: pressed ? 0.94 : 1 }]
        },
        style
      ]}
    >
      <Ionicons name={icon} size={size * 0.5} color={color ?? t.colors.text} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8
  }
});
