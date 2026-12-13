import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type IconButtonProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress?: () => void;
  size?: number;
  variant?: "plain" | "surface" | "primary" | "pass" | "onPhoto";
  badge?: number;
  disabled?: boolean;
  testID?: string;
  style?: StyleProp<ViewStyle>;
};

export function IconButton({ icon, label, onPress, size = 44, variant = "plain", badge, disabled, testID, style }: IconButtonProps) {
  const { colors } = useTheme();
  const variants = {
    plain: { bg: "transparent", fg: colors.text, border: "transparent" },
    surface: { bg: colors.surface, fg: colors.text, border: colors.border },
    primary: { bg: colors.primary, fg: colors.onPrimary, border: colors.primary },
    pass: { bg: colors.surface, fg: colors.textMuted, border: colors.borderStrong },
    onPhoto: { bg: "rgba(0,0,0,0.35)", fg: colors.onPhoto, border: "transparent" }
  }[variant];

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      hitSlop={8}
      disabled={disabled}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.base,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: variants.bg,
          borderColor: variants.border,
          opacity: disabled ? 0.5 : 1,
          transform: [{ scale: pressed ? 0.92 : 1 }]
        },
        variant === "primary" || variant === "pass" ? styles.raised : null,
        style
      ]}
    >
      <Ionicons name={icon} size={Math.round(size * 0.46)} color={variants.fg} />
      {badge ? (
        <View style={[styles.badge, { backgroundColor: colors.primary, borderColor: colors.background }]}>
          <Text variant="caption" weight="bold" tone="onPrimary">
            {badge > 99 ? "99+" : badge}
          </Text>
        </View>
      ) : null}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: "center", justifyContent: "center", borderWidth: 1 },
  raised: {
    shadowColor: "#000",
    shadowOpacity: 0.12,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: 6 },
    elevation: 4
  },
  badge: {
    position: "absolute",
    top: -2,
    right: -2,
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    paddingHorizontal: 5,
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 2
  }
});
