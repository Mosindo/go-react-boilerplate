import React from "react";
import { Pressable, StyleSheet, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { colors, radii, shadows } from "./tokens";

export type IconName = React.ComponentProps<typeof Ionicons>["name"];

export type IconButtonProps = {
  icon: IconName;
  label: string;
  onPress: () => void;
  size?: number;
  color?: string;
  background?: string;
  disabled?: boolean;
  elevated?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
};

export function IconButton({
  background = colors.surface,
  color = colors.text,
  disabled,
  elevated = false,
  icon,
  label,
  onPress,
  size = 44,
  style,
  testID
}: IconButtonProps) {
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      disabled={disabled}
      hitSlop={6}
      onPress={onPress}
      style={({ pressed }) => [
        styles.base,
        { width: size, height: size, backgroundColor: background },
        elevated ? shadows.floating : null,
        disabled ? styles.disabled : null,
        pressed ? styles.pressed : null,
        style
      ]}
      testID={testID}
    >
      <Ionicons color={color} name={icon} size={Math.round(size * 0.46)} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    borderRadius: radii.pill,
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1,
    borderColor: colors.border
  },
  disabled: {
    opacity: 0.4
  },
  pressed: {
    transform: [{ scale: 0.94 }]
  }
});
