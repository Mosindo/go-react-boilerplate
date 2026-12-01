import React from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useStyles, useTheme } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Text } from "./Text";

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
  loading = false,
  disabled = false,
  compact = false,
  style,
  testID,
  accessibilityHint
}: ButtonProps) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const inactive = disabled || loading;
  const fg =
    variant === "primary" ? theme.colors.onPrimary : variant === "danger" ? theme.colors.danger : theme.colors.text;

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
        compact ? styles.compact : null,
        styles[variant],
        pressed && variant === "primary" ? { backgroundColor: theme.colors.primaryPressed } : null,
        pressed && variant !== "primary" ? styles.pressed : null,
        inactive ? styles.disabled : null,
        style
      ]}
    >
      <View style={styles.row}>
        {loading ? (
          <ActivityIndicator color={fg} size="small" />
        ) : icon ? (
          <Ionicons color={fg} name={icon} size={18} />
        ) : null}
        <Text style={{ color: fg }} variant="label">
          {label}
        </Text>
      </View>
    </Pressable>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    base: {
      minHeight: 52,
      borderRadius: t.radius.pill,
      paddingHorizontal: t.spacing.lg,
      alignItems: "center",
      justifyContent: "center"
    },
    compact: { minHeight: 40, paddingHorizontal: t.spacing.md },
    row: { flexDirection: "row", alignItems: "center", gap: t.spacing.xs },
    primary: { backgroundColor: t.colors.primary },
    secondary: { backgroundColor: t.colors.surfaceAlt, borderWidth: 1, borderColor: t.colors.border },
    ghost: { backgroundColor: "transparent" },
    danger: { backgroundColor: t.colors.dangerSoft },
    pressed: { opacity: 0.75 },
    disabled: { opacity: 0.5 }
  });
