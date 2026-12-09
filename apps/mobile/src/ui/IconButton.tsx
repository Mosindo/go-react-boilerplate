import React from "react";
import { Pressable, StyleSheet, type PressableProps, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";

export type IconButtonProps = Omit<PressableProps, "style"> & {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  size?: number;
  color?: string;
  background?: string;
  style?: StyleProp<ViewStyle>;
};

export function IconButton({ icon, label, size = 44, color, background, style, ...props }: IconButtonProps) {
  const { colors } = useTheme();
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      hitSlop={8}
      style={({ pressed }) => [
        styles.base,
        { width: size, height: size, borderRadius: size / 2, backgroundColor: background ?? "transparent" },
        pressed ? { opacity: 0.7, transform: [{ scale: 0.96 }] } : null,
        style
      ]}
      {...props}
    >
      <Ionicons color={color ?? colors.text} name={icon} size={Math.round(size * 0.5)} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: "center", justifyContent: "center" }
});
