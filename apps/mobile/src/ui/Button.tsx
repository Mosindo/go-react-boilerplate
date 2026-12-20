import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Variant = "primary" | "secondary" | "ghost" | "danger";

export type ButtonProps = {
  label: string;
  onPress: () => void;
  variant?: Variant;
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
  const theme = useTheme();
  const { colors } = theme;
  const inactive = disabled || loading;

  const palette: Record<Variant, { bg: string; pressed: string; fg: string; border: string }> = {
    primary: { bg: colors.accent, pressed: colors.accentPressed, fg: colors.onAccent, border: colors.accent },
    secondary: { bg: colors.surface, pressed: colors.surfaceMuted, fg: colors.text, border: colors.borderStrong },
    ghost: { bg: "transparent", pressed: colors.surfaceMuted, fg: colors.accent, border: "transparent" },
    danger: { bg: colors.dangerSoft, pressed: colors.dangerSoft, fg: colors.danger, border: colors.danger }
  };
  const tone = palette[variant];

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityHint={accessibilityHint}
      aria-busy={loading}
      aria-disabled={inactive}
      disabled={inactive}
      hitSlop={6}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.base,
        size === "sm" ? styles.sm : styles.md,
        {
          backgroundColor: pressed ? tone.pressed : tone.bg,
          borderColor: tone.border,
          borderRadius: theme.radii.pill,
          opacity: inactive && !loading ? 0.5 : 1
        },
        style
      ]}
    >
      <View style={styles.content}>
        {loading ? (
          <ActivityIndicator color={tone.fg} size="small" />
        ) : icon ? (
          <Ionicons color={tone.fg} name={icon} size={size === "sm" ? 16 : 19} />
        ) : null}
        <Text style={{ color: tone.fg }} variant="label">
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    borderWidth: 1,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 20
  },
  md: { minHeight: 52 },
  sm: { minHeight: 38, paddingHorizontal: 14 },
  content: { flexDirection: "row", alignItems: "center", gap: 8 }
});
