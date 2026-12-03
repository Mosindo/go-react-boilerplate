import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme/ThemeProvider";
import { AppText } from "./Text";

type Variant = "primary" | "secondary" | "ghost" | "danger";

type ButtonProps = {
  label: string;
  onPress: () => void;
  variant?: Variant;
  icon?: keyof typeof Ionicons.glyphMap;
  loading?: boolean;
  disabled?: boolean;
  compact?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
  accessibilityHint?: string;
};

export function Button({
  label,
  onPress,
  variant = "primary",
  icon,
  loading,
  disabled,
  compact,
  style,
  testID,
  accessibilityHint
}: ButtonProps) {
  const t = useTheme();
  const palette: Record<Variant, { bg: string; pressed: string; fg: string; border: string }> = {
    primary: {
      bg: t.colors.primary,
      pressed: t.colors.primaryPressed,
      fg: t.colors.onPrimary,
      border: t.colors.primary
    },
    secondary: { bg: t.colors.surfaceAlt, pressed: t.colors.surfaceRaised, fg: t.colors.text, border: t.colors.border },
    ghost: { bg: "transparent", pressed: t.colors.surfaceAlt, fg: t.colors.text, border: "transparent" },
    danger: { bg: t.colors.dangerSoft, pressed: t.colors.dangerSoft, fg: t.colors.danger, border: t.colors.danger }
  };
  const p = palette[variant];
  const inactive = disabled || loading;
  return (
    <Pressable
      accessibilityHint={accessibilityHint}
      accessibilityLabel={label}
      accessibilityRole="button"
      accessibilityState={{ disabled: !!inactive, busy: !!loading }}
      disabled={inactive}
      onPress={onPress}
      style={({ pressed }) => [
        styles.base,
        compact ? styles.compact : styles.regular,
        { backgroundColor: pressed ? p.pressed : p.bg, borderColor: p.border, borderRadius: t.radii.pill },
        inactive && styles.inactive,
        style
      ]}
      testID={testID}
    >
      {loading ? (
        <ActivityIndicator color={p.fg} />
      ) : (
        <View style={styles.row}>
          {icon ? <Ionicons color={p.fg} name={icon} size={compact ? 16 : 18} /> : null}
          <AppText style={{ color: p.fg, fontWeight: "700" }} variant={compact ? "label" : "body"}>
            {label}
          </AppText>
        </View>
      )}
    </Pressable>
  );
}

type IconButtonProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  size?: number;
  color?: string;
  background?: string;
  testID?: string;
  badge?: number;
  disabled?: boolean;
};

export function IconButton({
  icon,
  label,
  onPress,
  size = 44,
  color,
  background,
  testID,
  badge,
  disabled
}: IconButtonProps) {
  const t = useTheme();
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      accessibilityState={{ disabled: !!disabled }}
      disabled={disabled}
      hitSlop={8}
      onPress={onPress}
      style={({ pressed }) => [
        styles.icon,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: background ?? (pressed ? t.colors.surfaceAlt : "transparent"),
          opacity: disabled ? 0.4 : pressed ? 0.85 : 1,
          transform: [{ scale: pressed ? 0.94 : 1 }]
        }
      ]}
      testID={testID}
    >
      <Ionicons color={color ?? t.colors.text} name={icon} size={Math.round(size * 0.5)} />
      {badge ? (
        <View style={[styles.badge, { backgroundColor: t.colors.primary }]}>
          <AppText style={{ color: t.colors.onPrimary, fontSize: 10, fontWeight: "800" }}>
            {badge > 9 ? "9+" : badge}
          </AppText>
        </View>
      ) : null}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: "center", justifyContent: "center", borderWidth: 1 },
  regular: { minHeight: 52, paddingHorizontal: 22 },
  compact: { minHeight: 38, paddingHorizontal: 14 },
  inactive: { opacity: 0.5 },
  row: { flexDirection: "row", alignItems: "center", gap: 8 },
  icon: { alignItems: "center", justifyContent: "center" },
  badge: {
    position: "absolute",
    top: 2,
    right: 2,
    minWidth: 18,
    height: 18,
    borderRadius: 9,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 4
  }
});
