import React from "react";
import { Pressable, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";

type Props = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  size?: number;
  color?: string;
  background?: string;
  disabled?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
};

export function IconButton({ icon, label, onPress, size = 22, color, background, disabled, style, testID }: Props) {
  const { colors } = useTheme();
  const dimension = size + 22;
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      disabled={disabled}
      hitSlop={8}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        {
          width: dimension,
          height: dimension,
          borderRadius: dimension / 2,
          alignItems: "center",
          justifyContent: "center",
          backgroundColor: background ?? "transparent",
          opacity: disabled ? 0.4 : pressed ? 0.7 : 1
        },
        style
      ]}
    >
      <Ionicons color={color ?? colors.text} name={icon} size={size} />
    </Pressable>
  );
}
