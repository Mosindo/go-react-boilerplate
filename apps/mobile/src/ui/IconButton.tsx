import React from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../theme";
import { Icon, type IconName } from "./Icon";
import { Text } from "./Text";

type Props = {
  icon: IconName;
  label: string;
  onPress?: () => void;
  size?: number;
  variant?: "plain" | "surface" | "accent" | "pass" | "like";
  badge?: number;
  disabled?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
};

export function IconButton({ icon, label, onPress, size = 44, variant = "plain", badge, disabled, style, testID }: Props) {
  const theme = useTheme();
  const { colors } = theme;
  const look = {
    plain: { bg: "transparent", fg: colors.text, border: "transparent" },
    surface: { bg: colors.surface, fg: colors.text, border: colors.border },
    accent: { bg: colors.accent, fg: colors.textOnAccent, border: colors.accent },
    pass: { bg: colors.surface, fg: colors.pass, border: colors.border },
    like: { bg: colors.like, fg: colors.textOnAccent, border: colors.like }
  }[variant];
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      disabled={disabled}
      hitSlop={8}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.base,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: look.bg,
          borderColor: look.border,
          opacity: disabled ? 0.4 : pressed ? 0.85 : 1,
          transform: [{ scale: pressed ? 0.94 : 1 }]
        },
        variant === "like" || variant === "pass" || variant === "accent" ? theme.shadow.floating : null,
        style
      ]}
    >
      <Icon name={icon} size={Math.round(size * 0.46)} color={look.fg} />
      {badge ? (
        <View style={[styles.badge, { backgroundColor: colors.accent, borderColor: colors.background }]}>
          <Text variant="caption" tone="onAccent" weight="700" style={styles.badgeText}>
            {badge > 99 ? "99+" : badge}
          </Text>
        </View>
      ) : null}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: "center", justifyContent: "center", borderWidth: 1 },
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
  },
  badgeText: { fontSize: 11, lineHeight: 14 }
});
