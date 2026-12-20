import React from "react";
import { Pressable, type StyleProp, type ViewStyle } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme, type ThemeColors } from "../theme";

type Props = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  size?: number;
  color?: keyof ThemeColors;
  background?: keyof ThemeColors;
  disabled?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
};

export function IconButton({
  icon,
  label,
  onPress,
  size = 22,
  color = "text",
  background,
  disabled,
  style,
  testID
}: Props) {
  const theme = useTheme();
  const dimension = size + 20;
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      aria-disabled={Boolean(disabled)}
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
          backgroundColor: background ? theme.colors[background] : "transparent",
          opacity: disabled ? 0.4 : pressed ? 0.7 : 1
        },
        style
      ]}
    >
      <Ionicons color={theme.colors[color]} name={icon} size={size} />
    </Pressable>
  );
}
