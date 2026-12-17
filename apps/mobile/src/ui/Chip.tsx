import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Pressable, View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type Props = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  icon?: keyof typeof Ionicons.glyphMap;
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected, onPress, icon, disabled, testID }: Props) {
  const { colors, radii } = useTheme();
  const content = (
    <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
      {icon ? <Ionicons name={icon} size={15} color={selected ? colors.onPrimary : colors.textMuted} /> : null}
      <Text variant="label" style={{ color: selected ? colors.onPrimary : colors.text }}>
        {label}
      </Text>
    </View>
  );
  const base = {
    paddingHorizontal: 14,
    paddingVertical: 9,
    borderRadius: radii.pill,
    borderWidth: 1,
    borderColor: selected ? colors.primary : colors.border,
    backgroundColor: selected ? colors.primary : colors.surface
  };
  if (!onPress) {
    return <View style={base}>{content}</View>;
  }
  return (
    <Pressable
      testID={testID}
      accessibilityRole="checkbox"
      accessibilityState={{ checked: !!selected, disabled: !!disabled }}
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [base, { opacity: disabled && !selected ? 0.45 : pressed ? 0.8 : 1 }]}
    >
      {content}
    </Pressable>
  );
}
