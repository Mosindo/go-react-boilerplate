import React from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type IconButtonProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  size?: number;
  tone?: "default" | "primary" | "muted" | "inverse";
  filled?: boolean;
  badge?: number;
  disabled?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
};

export function IconButton({ icon, label, onPress, size = 22, tone = "default", filled, badge, disabled, style, testID }: IconButtonProps) {
  const { colors } = useTheme();
  const color = { default: colors.text, primary: colors.primary, muted: colors.textMuted, inverse: "#FFFFFF" }[tone];
  const dimension = size + 22;
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      accessibilityState={{ disabled: !!disabled }}
      disabled={disabled}
      hitSlop={8}
      onPress={onPress}
      style={({ pressed }) => [
        styles.base,
        {
          width: dimension,
          height: dimension,
          borderRadius: dimension / 2,
          backgroundColor: filled ? colors.surface : pressed ? colors.surfaceMuted : "transparent",
          borderColor: filled ? colors.border : "transparent",
          opacity: disabled ? 0.4 : pressed ? 0.85 : 1
        },
        style
      ]}
      testID={testID}
    >
      <Ionicons color={color} name={icon} size={size} />
      {badge ? (
        <View style={[styles.badge, { backgroundColor: colors.primary, borderColor: colors.background }]}>
          <Text style={{ color: colors.onPrimary, fontSize: 11, lineHeight: 14 }} variant="label">
            {badge > 99 ? "99+" : String(badge)}
          </Text>
        </View>
      ) : null}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1
  },
  badge: {
    position: "absolute",
    top: 2,
    right: 0,
    minWidth: 20,
    height: 20,
    paddingHorizontal: 5,
    borderRadius: 10,
    borderWidth: 2,
    alignItems: "center",
    justifyContent: "center"
  }
});
