import React from "react";
import { Pressable, StyleSheet, type PressableProps, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { shadow, useTheme } from "../theme";

export type IconButtonProps = Omit<PressableProps, "style"> & {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  size?: number;
  color?: string;
  background?: string;
  raised?: boolean;
  style?: ViewStyle;
};

export function IconButton({
  icon,
  label,
  size = 44,
  color,
  background,
  raised,
  style,
  disabled,
  ...props
}: IconButtonProps) {
  const { colors } = useTheme();
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      hitSlop={8}
      disabled={disabled}
      style={({ pressed }) => [
        styles.base,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: background ?? "transparent",
          transform: [{ scale: pressed ? 0.94 : 1 }],
          opacity: disabled ? 0.4 : 1
        },
        raised ? shadow : null,
        style
      ]}
      {...props}
    >
      <Ionicons name={icon} size={Math.round(size * 0.48)} color={color ?? colors.text} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: "center", justifyContent: "center" }
});
